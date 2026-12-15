package runtime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	RuntimeBuiltin    = "builtin"
	RuntimePython     = "python"
	RuntimeNode       = "node"
	RuntimeTypeScript = "typescript"

	stateFileName = ".runtime_state.json"
)

// RuntimeStatus describes host availability of a script runtime.
type RuntimeStatus struct {
	Runtime    string `json:"runtime"`
	Available  bool   `json:"available"`
	Version    string `json:"version,omitempty"`
	Executable string `json:"executable,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Provider encapsulates environment detection, preparation, and command resolution for a script runtime.
type Provider interface {
	ID() string
	DetectHost(ctx context.Context) RuntimeStatus
	HasDependencies(dir string) bool
	IsEnvReady(dir string) bool
	PrepareEnv(ctx context.Context, dir string, onLine func(string)) (string, error)
	ResolveCommand(dir string, entry string, rawCommand []string) ([]string, error)
}

// StateStamp records the prepared runtime state and dependency hash inside a plugin directory.
type StateStamp struct {
	Runtime   string `json:"runtime"`
	Platform  string `json:"platform,omitempty"`
	DepHash   string `json:"dep_hash"`
	UpdatedAt string `json:"updated_at"`
}

func currentPlatform() string {
	return goruntime.GOOS + "/" + goruntime.GOARCH
}

// Manager holds all registered script runtime providers.
type Manager struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

var (
	defaultManagerOnce sync.Once
	defaultManagerInst *Manager
)

// DefaultManager returns the shared runtime manager with Python, Node.js, and TypeScript providers registered.
func DefaultManager() *Manager {
	defaultManagerOnce.Do(func() {
		defaultManagerInst = NewDefaultManager()
	})
	return defaultManagerInst
}

// NewDefaultManager constructs a runtime manager with all built-in script runtime providers.
func NewDefaultManager() *Manager {
	m := &Manager{
		providers: make(map[string]Provider),
	}
	m.Register(NewPythonProvider())
	m.Register(NewNodeProvider())
	m.Register(NewTypeScriptProvider())
	return m
}

// Register adds or replaces a runtime provider.
func (m *Manager) Register(p Provider) {
	if p == nil {
		return
	}
	m.mu.Lock()
	m.providers[NormalizeRuntimeID(p.ID())] = p
	m.mu.Unlock()
}

// Get returns a provider by runtime identifier.
func (m *Manager) Get(id string) (Provider, bool) {
	m.mu.RLock()
	p, ok := m.providers[NormalizeRuntimeID(id)]
	m.mu.RUnlock()
	return p, ok
}

// DetectAll checks host availability of all registered script runtimes.
func (m *Manager) DetectAll(ctx context.Context) []RuntimeStatus {
	order := []string{RuntimePython, RuntimeNode, RuntimeTypeScript}
	m.mu.RLock()
	seen := make(map[string]bool)
	var keys []string
	for _, k := range order {
		if _, ok := m.providers[k]; ok {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var extra []string
	for k := range m.providers {
		if !seen[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	keys = append(keys, extra...)

	providers := make([]Provider, 0, len(keys))
	for _, k := range keys {
		providers = append(providers, m.providers[k])
	}
	m.mu.RUnlock()

	results := make([]RuntimeStatus, 0, len(providers))
	for _, p := range providers {
		results = append(results, p.DetectHost(ctx))
	}
	return results
}

// NormalizeRuntimeID maps common aliases (e.g. js, py, ts) to canonical runtime IDs.
func NormalizeRuntimeID(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", RuntimeBuiltin, "go", "default":
		return RuntimeBuiltin
	case RuntimePython, "py", "python3":
		return RuntimePython
	case RuntimeNode, "js", "javascript", "nodejs":
		return RuntimeNode
	case RuntimeTypeScript, "ts":
		return RuntimeTypeScript
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

// InferRuntime determines the effective runtime from manifest fields, entry file, command, and directory contents.
func (m *Manager) InferRuntime(dir, explicitRuntime, entry string, command []string) string {
	if norm := NormalizeRuntimeID(explicitRuntime); norm != "" && norm != RuntimeBuiltin {
		return norm
	}
	checkTarget := func(target string) string {
		ext := strings.ToLower(filepath.Ext(strings.TrimSpace(target)))
		switch ext {
		case ".py":
			return RuntimePython
		case ".ts", ".mts", ".cts":
			return RuntimeTypeScript
		case ".js", ".mjs", ".cjs":
			return RuntimeNode
		}
		return ""
	}
	if rt := checkTarget(entry); rt != "" {
		return rt
	}
	if len(command) > 0 {
		cmd0 := strings.ToLower(filepath.Base(strings.TrimSpace(command[0])))
		cmd0 = strings.TrimSuffix(cmd0, ".exe")
		cmd0 = strings.TrimSuffix(cmd0, ".cmd")
		switch {
		case cmd0 == "python" || cmd0 == "python3" || strings.HasPrefix(cmd0, "python3.") || cmd0 == "py":
			return RuntimePython
		case cmd0 == "tsx" || cmd0 == "ts-node":
			return RuntimeTypeScript
		case cmd0 == "node" || cmd0 == "nodejs":
			for _, arg := range command[1:] {
				if rt := checkTarget(arg); rt != "" {
					return rt
				}
			}
			return RuntimeNode
		}
		for _, arg := range command {
			if rt := checkTarget(arg); rt != "" {
				return rt
			}
		}
	}
	if fileExists(filepath.Join(dir, "requirements.txt")) || fileExists(filepath.Join(dir, "pyproject.toml")) {
		return RuntimePython
	}
	if fileExists(filepath.Join(dir, "tsconfig.json")) {
		return RuntimeTypeScript
	}
	if fileExists(filepath.Join(dir, "package.json")) {
		return RuntimeNode
	}
	return RuntimeBuiltin
}

// HasDependencies returns true if the plugin declares dependencies or requires environment setup.
func (m *Manager) HasDependencies(runtimeID, dir string) bool {
	p, ok := m.Get(runtimeID)
	if !ok {
		return false
	}
	return p.HasDependencies(dir)
}

// IsEnvReady reports whether the isolated environment for the plugin is prepared and up to date.
func (m *Manager) IsEnvReady(runtimeID, dir string) bool {
	p, ok := m.Get(runtimeID)
	if !ok {
		return true
	}
	return p.IsEnvReady(dir)
}

// PrepareEnv prepares the isolated environment for a plugin directory.
func (m *Manager) PrepareEnv(ctx context.Context, runtimeID, dir string, onLine func(string)) (string, error) {
	p, ok := m.Get(runtimeID)
	if !ok {
		if NormalizeRuntimeID(runtimeID) == RuntimeBuiltin {
			return "", nil
		}
		return "", fmt.Errorf("unsupported plugin runtime: %s", runtimeID)
	}
	return p.PrepareEnv(ctx, dir, onLine)
}

// ResolveCommand translates manifest entry/command into an executable command slice for the runtime.
func (m *Manager) ResolveCommand(runtimeID, dir, entry string, rawCommand []string) ([]string, error) {
	p, ok := m.Get(runtimeID)
	if !ok {
		if len(rawCommand) > 0 {
			out := make([]string, len(rawCommand))
			copy(out, rawCommand)
			return out, nil
		}
		return nil, fmt.Errorf("unsupported plugin runtime: %s", runtimeID)
	}
	return p.ResolveCommand(dir, entry, rawCommand)
}

// LineNotifyWriter buffers stdout/stderr bytes and triggers a callback for each non-empty line.
type LineNotifyWriter struct {
	buf     bytes.Buffer
	pending string
	onLine  func(string)
	mu      sync.Mutex
}

// NewLineNotifyWriter creates a synchronized line-notifying writer.
func NewLineNotifyWriter(onLine func(string)) *LineNotifyWriter {
	return &LineNotifyWriter{onLine: onLine}
}

func (w *LineNotifyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf.Write(p)
	if w.onLine == nil {
		return len(p), nil
	}
	normalized := strings.ReplaceAll(string(p), "\r", "\n")
	w.pending += normalized
	for {
		idx := strings.IndexByte(w.pending, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimSpace(w.pending[:idx])
		w.pending = w.pending[idx+1:]
		if line != "" {
			w.onLine(line)
		}
	}
	return len(p), nil
}

func (w *LineNotifyWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func computeFilesHash(dir string, names ...string) string {
	h := sha256.New()
	for _, name := range names {
		full := filepath.Join(dir, name)
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		_, _ = fmt.Fprintf(h, "%s:%d:", name, len(data))
		_, _ = h.Write(data)
		_, _ = h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func readStateStamp(dir string) (*StateStamp, error) {
	data, err := os.ReadFile(filepath.Join(dir, stateFileName))
	if err != nil {
		return nil, err
	}
	var stamp StateStamp
	if err := json.Unmarshal(data, &stamp); err != nil {
		return nil, err
	}
	return &stamp, nil
}

func writeStateStamp(dir, runtimeID, depHash string) error {
	stamp := StateStamp{
		Runtime:   runtimeID,
		Platform:  currentPlatform(),
		DepHash:   depHash,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.MarshalIndent(stamp, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, stateFileName), data, 0644)
}
