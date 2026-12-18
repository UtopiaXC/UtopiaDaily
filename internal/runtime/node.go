package runtime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

type NodeProvider struct{}

func NewNodeProvider() *NodeProvider {
	return &NodeProvider{}
}

func (p *NodeProvider) ID() string {
	return RuntimeNode
}

func (p *NodeProvider) HasDependencies(dir string) bool {
	return fileExists(filepath.Join(dir, "package.json"))
}

func nodeDepsHash(dir string) string {
	return computeFilesHash(dir, "package.json", "package-lock.json", "tsconfig.json")
}

func (p *NodeProvider) IsEnvReady(dir string) bool {
	if !p.HasDependencies(dir) {
		if stamp, err := readStateStamp(dir); err == nil && stamp.Platform != "" && stamp.Platform != currentPlatform() {
			return false
		}
		_, _, _, _, err := findNodeExecutable(context.Background())
		return err == nil
	}
	if !dirExists(filepath.Join(dir, "node_modules")) {
		return false
	}
	if stamp, err := readStateStamp(dir); err == nil && stamp.Runtime == RuntimeNode {
		if stamp.Platform != "" && stamp.Platform != currentPlatform() {
			return false
		}
		if stamp.DepHash != "" && stamp.DepHash != nodeDepsHash(dir) {
			return false
		}
	}
	_, _, _, _, err := findNodeExecutable(context.Background())
	return err == nil
}

func (p *NodeProvider) DetectHost(ctx context.Context) RuntimeStatus {
	nodeExe, ver, _, _, err := findNodeExecutable(ctx)
	if err != nil {
		return RuntimeStatus{
			Runtime:   RuntimeNode,
			Available: false,
			Detail:    err.Error(),
		}
	}
	npmExe, npmErr := findNPMExecutable()
	detail := ""
	if npmErr != nil {
		detail = "npm not found: dependency installation unavailable"
	} else {
		detail = "npm: " + npmExe
	}
	return RuntimeStatus{
		Runtime:    RuntimeNode,
		Available:  true,
		Version:    ver,
		Executable: nodeExe,
		Detail:     detail,
	}
}

func (p *NodeProvider) PrepareEnv(ctx context.Context, dir string, onLine func(string)) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	out := NewLineNotifyWriter(onLine)

	if !fileExists(filepath.Join(absDir, "package.json")) {
		_ = writeStateStamp(absDir, RuntimeNode, nodeDepsHash(absDir))
		return "", nil
	}

	npmExe, err := findNPMExecutable()
	if err != nil {
		return "", err
	}

	args := []string{"install", "--omit=dev", "--no-audit", "--no-fund"}
	if fileExists(filepath.Join(absDir, "package-lock.json")) {
		args = []string{"ci", "--omit=dev", "--no-audit", "--no-fund"}
	}
	if onLine != nil {
		onLine("npm " + strings.Join(args, " "))
	}

	proxyExtra, proxyCleanup, _ := netutil.ResolveProxyEnvVars(ctx)
	if proxyCleanup != nil {
		defer proxyCleanup()
	}

	cmd := exec.CommandContext(ctx, npmExe, args...)
	cmd.Dir = absDir
	if len(proxyExtra) > 0 {
		cmd.Env = netutil.MergeSubprocessEnv(os.Environ(), proxyExtra)
	}
	cmd.Stdout = out
	cmd.Stderr = io.Writer(out)
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("npm %s failed: %w", args[0], err)
	}

	_ = writeStateStamp(absDir, RuntimeNode, nodeDepsHash(absDir))
	return "", nil
}

func (p *NodeProvider) ResolveCommand(dir string, entry string, rawCommand []string) ([]string, error) {
	nodeExe, _, _, _, err := findNodeExecutable(context.Background())
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(entry) != "" {
		return []string{nodeExe, entry}, nil
	}
	if len(rawCommand) == 0 {
		return nil, errors.New("plugin command and entry are both empty")
	}
	out := make([]string, len(rawCommand))
	copy(out, rawCommand)
	cmd0 := strings.ToLower(strings.TrimSuffix(filepath.Base(strings.TrimSpace(out[0])), ".exe"))
	if cmd0 == "node" || cmd0 == "nodejs" {
		out[0] = nodeExe
	}
	return out, nil
}

type TypeScriptProvider struct{}

func NewTypeScriptProvider() *TypeScriptProvider {
	return &TypeScriptProvider{}
}

func (p *TypeScriptProvider) ID() string {
	return RuntimeTypeScript
}

func (p *TypeScriptProvider) HasDependencies(dir string) bool {
	if fileExists(filepath.Join(dir, "package.json")) {
		return true
	}
	_, _, major, minor, err := findNodeExecutable(context.Background())
	if err != nil {
		return true
	}
	return !nodeSupportsNativeTS(major, minor)
}

func localTSXBinary(dir string) string {
	if goruntime.GOOS == "windows" {
		cmdPath := filepath.Join(dir, "node_modules", ".bin", "tsx.cmd")
		if fileExists(cmdPath) {
			return cmdPath
		}
		exePath := filepath.Join(dir, "node_modules", ".bin", "tsx.exe")
		if fileExists(exePath) {
			return exePath
		}
		return cmdPath
	}
	return filepath.Join(dir, "node_modules", ".bin", "tsx")
}

func (p *TypeScriptProvider) IsEnvReady(dir string) bool {
	hasPkg := fileExists(filepath.Join(dir, "package.json"))
	if hasPkg && !dirExists(filepath.Join(dir, "node_modules")) {
		return false
	}
	if stamp, err := readStateStamp(dir); err == nil && stamp.Runtime == RuntimeTypeScript {
		if stamp.Platform != "" && stamp.Platform != currentPlatform() {
			return false
		}
		if stamp.DepHash != "" && stamp.DepHash != nodeDepsHash(dir) {
			return false
		}
	}
	if fileExists(localTSXBinary(dir)) {
		return true
	}
	_, _, major, minor, err := findNodeExecutable(context.Background())
	if err == nil && nodeSupportsNativeTS(major, minor) {
		return true
	}
	if _, err := exec.LookPath(tsxExecName()); err == nil {
		return true
	}
	return false
}

func (p *TypeScriptProvider) DetectHost(ctx context.Context) RuntimeStatus {
	nodeExe, ver, major, minor, err := findNodeExecutable(ctx)
	if err != nil {
		return RuntimeStatus{
			Runtime:   RuntimeTypeScript,
			Available: false,
			Detail:    err.Error(),
		}
	}
	if nodeSupportsNativeTS(major, minor) {
		return RuntimeStatus{
			Runtime:    RuntimeTypeScript,
			Available:  true,
			Version:    ver,
			Executable: nodeExe,
			Detail:     "native strip-types supported",
		}
	}
	if tsxPath, tsxErr := exec.LookPath(tsxExecName()); tsxErr == nil {
		return RuntimeStatus{
			Runtime:    RuntimeTypeScript,
			Available:  true,
			Version:    ver,
			Executable: tsxPath,
			Detail:     "node: " + nodeExe,
		}
	}
	if npmExe, npmErr := findNPMExecutable(); npmErr == nil {
		return RuntimeStatus{
			Runtime:    RuntimeTypeScript,
			Available:  true,
			Version:    ver,
			Executable: nodeExe,
			Detail:     "tsx provisioned per plugin via " + npmExe,
		}
	}
	return RuntimeStatus{
		Runtime:    RuntimeTypeScript,
		Available:  false,
		Version:    ver,
		Executable: nodeExe,
		Detail:     "Node < 22.6 requires npm or tsx to run TypeScript",
	}
}

func (p *TypeScriptProvider) PrepareEnv(ctx context.Context, dir string, onLine func(string)) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	out := NewLineNotifyWriter(onLine)

	nodeExe, _, major, minor, nodeErr := findNodeExecutable(ctx)
	if nodeErr != nil {
		return "", nodeErr
	}

	hasPkg := fileExists(filepath.Join(absDir, "package.json"))
	needTSX := !nodeSupportsNativeTS(major, minor)

	if hasPkg || needTSX {
		npmExe, npmErr := findNPMExecutable()
		if npmErr != nil {
			if !hasPkg && nodeSupportsNativeTS(major, minor) {
				_ = writeStateStamp(absDir, RuntimeTypeScript, nodeDepsHash(absDir))
				return "using Node.js native TypeScript execution at " + nodeExe + "\n", nil
			}
			return out.String(), npmErr
		}

		proxyExtra, proxyCleanup, _ := netutil.ResolveProxyEnvVars(ctx)
		if proxyCleanup != nil {
			defer proxyCleanup()
		}

		if hasPkg {
			args := []string{"install", "--no-audit", "--no-fund"}
			if fileExists(filepath.Join(absDir, "package-lock.json")) {
				args = []string{"ci", "--no-audit", "--no-fund"}
			}
			if onLine != nil {
				onLine("npm " + strings.Join(args, " "))
			}
			cmd := exec.CommandContext(ctx, npmExe, args...)
			cmd.Dir = absDir
			if len(proxyExtra) > 0 {
				cmd.Env = netutil.MergeSubprocessEnv(os.Environ(), proxyExtra)
			}
			cmd.Stdout = out
			cmd.Stderr = io.Writer(out)
			if err := cmd.Run(); err != nil {
				return out.String(), fmt.Errorf("npm %s failed: %w", args[0], err)
			}
		}

		if needTSX && !fileExists(localTSXBinary(absDir)) {
			if onLine != nil {
				onLine("npm install --no-save tsx")
			}
			cmd := exec.CommandContext(ctx, npmExe, "install", "--no-save", "--no-audit", "--no-fund", "tsx")
			cmd.Dir = absDir
			if len(proxyExtra) > 0 {
				cmd.Env = netutil.MergeSubprocessEnv(os.Environ(), proxyExtra)
			}
			cmd.Stdout = out
			cmd.Stderr = io.Writer(out)
			if err := cmd.Run(); err != nil {
				return out.String(), fmt.Errorf("npm install tsx failed: %w", err)
			}
		}
	}

	_ = writeStateStamp(absDir, RuntimeTypeScript, nodeDepsHash(absDir))
	return "", nil
}

func (p *TypeScriptProvider) ResolveCommand(dir string, entry string, rawCommand []string) ([]string, error) {
	targetEntry := strings.TrimSpace(entry)
	var extraArgs []string
	if targetEntry == "" && len(rawCommand) > 0 {
		cmd0 := strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(filepath.Base(strings.TrimSpace(rawCommand[0])), ".exe"), ".cmd"))
		if cmd0 == "tsx" || cmd0 == "ts-node" || cmd0 == "node" || cmd0 == "nodejs" {
			if len(rawCommand) > 1 {
				targetEntry = rawCommand[1]
				if len(rawCommand) > 2 {
					extraArgs = rawCommand[2:]
				}
			}
		} else {
			out := make([]string, len(rawCommand))
			copy(out, rawCommand)
			return out, nil
		}
	}
	if targetEntry == "" {
		return nil, errors.New("typescript plugin missing entry script")
	}

	tsxLocal := localTSXBinary(dir)
	if fileExists(tsxLocal) {
		absTSX, err := filepath.Abs(tsxLocal)
		if err == nil {
			tsxLocal = absTSX
		}
		return append([]string{tsxLocal, targetEntry}, extraArgs...), nil
	}

	if nodeExe, _, major, minor, err := findNodeExecutable(context.Background()); err == nil {
		if major >= 23 && minor >= 6 || major >= 24 {
			return append([]string{nodeExe, targetEntry}, extraArgs...), nil
		}
		if nodeSupportsNativeTS(major, minor) {
			return append([]string{nodeExe, "--experimental-strip-types", targetEntry}, extraArgs...), nil
		}
	}

	if tsxGlobal, err := exec.LookPath(tsxExecName()); err == nil {
		return append([]string{tsxGlobal, targetEntry}, extraArgs...), nil
	}

	return nil, errors.New("typescript runtime requires plugin environment initialization or Node.js >= 22.6")
}

func tsxExecName() string {
	if goruntime.GOOS == "windows" {
		return "tsx.cmd"
	}
	return "tsx"
}

func findNodeExecutable(ctx context.Context) (string, string, int, int, error) {
	candidates := []string{"node", "nodejs"}
	if goruntime.GOOS == "windows" {
		if prog := os.Getenv("ProgramFiles"); prog != "" {
			candidates = append(candidates, filepath.Join(prog, "nodejs", "node.exe"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates, filepath.Join(local, "Programs", "nodejs", "node.exe"))
		}
	}

	for _, name := range candidates {
		exe := name
		if !filepath.IsAbs(name) {
			found, err := exec.LookPath(name)
			if err != nil {
				continue
			}
			exe = found
		} else if !fileExists(name) {
			continue
		}

		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		out, err := exec.CommandContext(probeCtx, exe, "-v").Output()
		cancel()
		if err != nil {
			continue
		}
		ver := strings.TrimSpace(string(out))
		major, minor := parseNodeVersion(ver)
		if major > 0 {
			return exe, ver, major, minor, nil
		}
	}
	return "", "", 0, 0, errors.New("node executable not found in PATH")
}

func findNPMExecutable() (string, error) {
	if goruntime.GOOS == "windows" {
		for _, name := range []string{"npm.cmd", "npm.exe"} {
			if p, err := exec.LookPath(name); err == nil {
				return p, nil
			}
		}
		if prog := os.Getenv("ProgramFiles"); prog != "" {
			cand := filepath.Join(prog, "nodejs", "npm.cmd")
			if fileExists(cand) {
				return cand, nil
			}
		}
	}
	if p, err := exec.LookPath("npm"); err == nil {
		return p, nil
	}
	return "", errors.New("npm executable not found in PATH")
}

func parseNodeVersion(raw string) (int, int) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	parts := strings.Split(trimmed, ".")
	if len(parts) == 0 {
		return 0, 0
	}
	major, _ := strconv.Atoi(parts[0])
	minor := 0
	if len(parts) > 1 {
		minor, _ = strconv.Atoi(parts[1])
	}
	return major, minor
}

func nodeSupportsNativeTS(major, minor int) bool {
	return major > 22 || (major == 22 && minor >= 6)
}
