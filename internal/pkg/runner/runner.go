package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

type TaskInput struct {
	TaskID  string                 `json:"task_id"`
	Config  map[string]interface{} `json:"config"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

type TaskOutput struct {
	Status  string          `json:"status"`
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message,omitempty"`
}

type LocalPluginRunner struct {
	DefaultTimeout time.Duration
}

func NewLocalPluginRunner(defaultTimeout time.Duration) *LocalPluginRunner {
	if defaultTimeout <= 0 {
		defaultTimeout = 120 * time.Second
	}
	return &LocalPluginRunner{DefaultTimeout: defaultTimeout}
}

// BuildSubprocessEnv prepares a clean UTF-8 environment for external script runtimes,
// stripping conflicting Python prefix vars and applying optional proxy overrides.
func BuildSubprocessEnv(base []string, extra map[string]string) []string {
	skip := map[string]bool{
		"PYTHONHOME":       true,
		"PYTHONPATH":       true,
		"PYTHONUTF8":       true,
		"PYTHONIOENCODING": true,
		"LC_ALL":           true,
	}
	for k := range extra {
		skip[strings.ToUpper(k)] = true
	}

	out := make([]string, 0, len(base)+8+len(extra))
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if skip[strings.ToUpper(k)] {
			continue
		}
		out = append(out, entry)
	}
	out = append(out,
		"PYTHONUTF8=1",
		"PYTHONIOENCODING=utf-8",
		"LC_ALL=C.UTF-8",
	)
	for k, v := range extra {
		out = append(out, k+"="+v)
	}
	return out
}

func resolveProxyEnvVars(ctx context.Context) (map[string]string, func(), error) {
	cfg, ok := netutil.ProxyConfigFromContext(ctx)
	if !ok || !cfg.Enabled || strings.TrimSpace(cfg.URL) == "" {
		return nil, nil, nil
	}
	parsed, err := netutil.ValidateProxyURL(cfg.URL)
	if err != nil {
		return nil, nil, err
	}

	env := make(map[string]string)
	noProxy := strings.TrimSpace(cfg.NoProxy)
	if noProxy != "" {
		env["NO_PROXY"] = noProxy
		env["no_proxy"] = noProxy
	}

	var cleanup func()
	scheme := strings.ToLower(parsed.Scheme)
	switch scheme {
	case "http", "https":
		u := strings.TrimSpace(cfg.URL)
		env["HTTP_PROXY"] = u
		env["HTTPS_PROXY"] = u
		env["ALL_PROXY"] = u
		env["http_proxy"] = u
		env["https_proxy"] = u
		env["all_proxy"] = u
		env["NODE_USE_ENV_PROXY"] = "1"
	case "socks5", "socks5h":
		bridgeURL, stopFn, bErr := netutil.StartLocalHTTPProxyBridge(cfg)
		if bErr != nil {
			return nil, nil, bErr
		}
		cleanup = stopFn
		raw := strings.TrimSpace(cfg.URL)
		env["HTTP_PROXY"] = bridgeURL
		env["HTTPS_PROXY"] = bridgeURL
		env["ALL_PROXY"] = raw
		env["http_proxy"] = bridgeURL
		env["https_proxy"] = bridgeURL
		env["all_proxy"] = raw
		env["NODE_USE_ENV_PROXY"] = "1"
	default:
		return nil, nil, fmt.Errorf("unsupported proxy scheme: %s", url.QueryEscape(scheme))
	}
	return env, cleanup, nil
}

func (r *LocalPluginRunner) ExecutePlugin(
	ctx context.Context,
	workingDir string,
	command []string,
	input TaskInput,
) (*TaskOutput, error) {
	if len(command) == 0 {
		return nil, errors.New("command cannot be empty")
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, r.DefaultTimeout)
	defer cancel()

	proxyExtra, proxyCleanup, proxyErr := resolveProxyEnvVars(ctx)
	if proxyErr != nil {
		slog.Warn("Global proxy configuration ignored for plugin due to invalid settings", "error", proxyErr)
	}
	if proxyCleanup != nil {
		defer proxyCleanup()
	}

	cmd := exec.CommandContext(timeoutCtx, command[0], command[1:]...)
	cmd.Dir = workingDir
	cmd.Env = BuildSubprocessEnv(os.Environ(), proxyExtra)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start plugin process: %w", err)
	}

	go func() {
		defer func() { _ = stdinPipe.Close() }()
		_ = json.NewEncoder(stdinPipe).Encode(input)
	}()

	waitErr := cmd.Wait()

	if stderrBuf.Len() > 0 {
		slog.Info("Plugin stderr output", "dir", workingDir, "stderr", stderrBuf.String())
	}

	if waitErr != nil {
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("plugin execution timed out after %v", r.DefaultTimeout)
		}
		return nil, fmt.Errorf("plugin exited with error: %w, stderr: %s", waitErr, stderrBuf.String())
	}

	var output TaskOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &output); err != nil {
		return nil, fmt.Errorf("parse plugin output JSON: %w (raw: %s)", err, stdoutBuf.String())
	}

	return &output, nil
}
