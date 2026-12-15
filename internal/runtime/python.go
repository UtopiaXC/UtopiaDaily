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
	"sort"
	"strings"
	"time"
)

type PythonProvider struct{}

func NewPythonProvider() *PythonProvider {
	return &PythonProvider{}
}

func (p *PythonProvider) ID() string {
	return RuntimePython
}

// VenvPythonPath returns the OS-specific Python executable path inside dir/.venv.
func VenvPythonPath(dir string) string {
	if goruntime.GOOS == "windows" {
		winPath := filepath.Join(dir, ".venv", "Scripts", "python.exe")
		if fileExists(winPath) {
			return winPath
		}
		unixFallback := filepath.Join(dir, ".venv", "bin", "python")
		if fileExists(unixFallback) {
			return unixFallback
		}
		return winPath
	}
	return filepath.Join(dir, ".venv", "bin", "python")
}

// IsPythonCommand reports whether command[0] invokes a Python interpreter.
func IsPythonCommand(cmd []string) bool {
	if len(cmd) == 0 {
		return false
	}
	base := strings.ToLower(filepath.Base(strings.TrimSpace(cmd[0])))
	base = strings.TrimSuffix(base, ".exe")
	return base == "python" || base == "python3" || strings.HasPrefix(base, "python3.") || base == "py"
}

// IsWindowsStoreAlias reports whether exePath points to the Windows Store AppExecAlias stub that exits with 9009.
func IsWindowsStoreAlias(exePath string) bool {
	if goruntime.GOOS != "windows" {
		return false
	}
	norm := strings.ToLower(filepath.Clean(exePath))
	return strings.Contains(norm, `\microsoft\windowsapps\`) || strings.Contains(norm, `/microsoft/windowsapps/`)
}

func (p *PythonProvider) HasDependencies(dir string) bool {
	return fileExists(filepath.Join(dir, "requirements.txt")) || fileExists(filepath.Join(dir, "pyproject.toml"))
}

func pythonDepsHash(dir string) string {
	return computeFilesHash(dir, "requirements.txt", "pyproject.toml")
}

func cleanPythonEnv() []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+3)
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(k, "PYTHONHOME") || strings.EqualFold(k, "PYTHONPATH") ||
			strings.EqualFold(k, "PYTHONUTF8") || strings.EqualFold(k, "PYTHONIOENCODING") {
			continue
		}
		out = append(out, entry)
	}
	out = append(out, "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8")
	return out
}

func (p *PythonProvider) IsEnvReady(dir string) bool {
	if !p.HasDependencies(dir) {
		if py := VenvPythonPath(dir); fileExists(py) {
			if stamp, err := readStateStamp(dir); err == nil && stamp.Platform != "" && stamp.Platform != currentPlatform() {
				return false
			}
			if _, _, ok := probePythonExecutable(context.Background(), py); ok {
				return true
			}
			return false
		}
		stamp, err := readStateStamp(dir)
		if err != nil || stamp.Runtime != RuntimePython {
			return false
		}
		if stamp.Platform != "" && stamp.Platform != currentPlatform() {
			return false
		}
		_, _, err = findValidPython(context.Background())
		return err == nil
	}
	py := VenvPythonPath(dir)
	if !fileExists(py) {
		return false
	}
	stamp, err := readStateStamp(dir)
	if err != nil || stamp.Runtime != RuntimePython {
		return false
	}
	if stamp.Platform != "" && stamp.Platform != currentPlatform() {
		return false
	}
	if stamp.DepHash != "" && stamp.DepHash != pythonDepsHash(dir) {
		return false
	}
	return true
}

type pythonCandidate struct {
	exe     string
	preArgs []string
}

func probePythonExecutable(ctx context.Context, exe string, preArgs ...string) (string, string, bool) {
	if exe == "" || IsWindowsStoreAlias(exe) {
		return "", "", false
	}
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	args := append([]string{}, preArgs...)
	args = append(args, "-c", "import sys, json, ssl, urllib.request; print(sys.executable); print(sys.version.split()[0])")
	cmd := exec.CommandContext(probeCtx, exe, args...)
	cmd.Env = cleanPythonEnv()
	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 0 {
		return "", "", false
	}
	realExe := strings.TrimSpace(lines[0])
	if realExe == "" || IsWindowsStoreAlias(realExe) {
		return "", "", false
	}
	ver := ""
	if len(lines) > 1 {
		ver = strings.TrimSpace(lines[1])
	}
	return realExe, ver, true
}

func findValidPython(ctx context.Context) (string, string, error) {
	var candidates []pythonCandidate

	if goruntime.GOOS == "windows" {
		if pyLauncher, err := exec.LookPath("py"); err == nil {
			candidates = append(candidates, pythonCandidate{exe: pyLauncher, preArgs: []string{"-3"}})
		}
	}
	for _, name := range []string{"python3", "python"} {
		if found, err := exec.LookPath(name); err == nil {
			candidates = append(candidates, pythonCandidate{exe: found})
		}
	}
	if goruntime.GOOS == "windows" {
		var extraGlobs []string
		if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
			extraGlobs = append(extraGlobs, filepath.Join(localApp, "Programs", "Python", "Python3*", "python.exe"))
		}
		if progFiles := os.Getenv("ProgramFiles"); progFiles != "" {
			extraGlobs = append(extraGlobs, filepath.Join(progFiles, "Python3*", "python.exe"))
		}
		extraGlobs = append(extraGlobs, `C:\Python3*\python.exe`)
		for _, pattern := range extraGlobs {
			matches, err := filepath.Glob(pattern)
			if err == nil {
				sort.Sort(sort.Reverse(sort.StringSlice(matches)))
				for _, m := range matches {
					candidates = append(candidates, pythonCandidate{exe: m})
				}
			}
		}
	}

	seen := make(map[string]bool)
	for _, cand := range candidates {
		key := strings.ToLower(cand.exe) + "|" + strings.Join(cand.preArgs, ",")
		if seen[key] {
			continue
		}
		seen[key] = true
		if realExe, ver, ok := probePythonExecutable(ctx, cand.exe, cand.preArgs...); ok {
			return realExe, ver, nil
		}
	}

	return "", "", errors.New("no working Python 3 interpreter found in PATH or standard locations")
}

func (p *PythonProvider) DetectHost(ctx context.Context) RuntimeStatus {
	if uvPath, err := exec.LookPath("uv"); err == nil {
		if realPy, ver, pyErr := findValidPython(ctx); pyErr == nil {
			return RuntimeStatus{
				Runtime:    RuntimePython,
				Available:  true,
				Version:    ver,
				Executable: realPy,
				Detail:     "uv: " + uvPath,
			}
		}
		return RuntimeStatus{
			Runtime:    RuntimePython,
			Available:  true,
			Version:    "uv-managed",
			Executable: uvPath,
			Detail:     "uv can provision managed Python automatically",
		}
	}

	realPy, ver, err := findValidPython(ctx)
	if err != nil {
		return RuntimeStatus{
			Runtime:   RuntimePython,
			Available: false,
			Detail:    err.Error(),
		}
	}
	return RuntimeStatus{
		Runtime:    RuntimePython,
		Available:  true,
		Version:    ver,
		Executable: realPy,
	}
}

func (p *PythonProvider) PrepareEnv(ctx context.Context, dir string, onLine func(string)) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	venvDir := filepath.Join(absDir, ".venv")
	reqFile := filepath.Join(absDir, "requirements.txt")
	pyprojFile := filepath.Join(absDir, "pyproject.toml")
	hasReq := fileExists(reqFile)
	hasPyproj := fileExists(pyprojFile)

	if !hasReq && !hasPyproj {
		if _, _, err := findValidPython(ctx); err != nil {
			return "", err
		}
		if err := writeStateStamp(absDir, RuntimePython, pythonDepsHash(absDir)); err != nil {
			return "", err
		}
		return "", nil
	}

	out := NewLineNotifyWriter(onLine)
	runStep := func(name string, args ...string) error {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = absDir
		cmd.Env = cleanPythonEnv()
		cmd.Stdout = out
		cmd.Stderr = io.Writer(out)
		return cmd.Run()
	}

	if uvPath, err := exec.LookPath("uv"); err == nil {
		venvArgs := []string{"venv", "--clear", venvDir}
		if realPy, _, pyErr := findValidPython(ctx); pyErr == nil {
			venvArgs = []string{"venv", "--clear", "--python", realPy, venvDir}
		}
		if onLine != nil {
			onLine("uv " + strings.Join(venvArgs, " "))
		}
		if err := runStep(uvPath, venvArgs...); err != nil {
			return out.String(), fmt.Errorf("uv venv failed: %w", err)
		}

		pyBin := VenvPythonPath(absDir)
		if !fileExists(pyBin) {
			return out.String(), fmt.Errorf("virtual environment python not found at %s", pyBin)
		}

		if hasReq {
			if onLine != nil {
				onLine("uv pip install -r requirements.txt")
			}
			if err := runStep(uvPath, "pip", "install", "--python", pyBin, "-r", reqFile); err != nil {
				return out.String(), fmt.Errorf("uv pip install failed: %w", err)
			}
		} else if hasPyproj {
			if onLine != nil {
				onLine("uv pip install -e .")
			}
			if err := runStep(uvPath, "pip", "install", "--python", pyBin, "."); err != nil {
				return out.String(), fmt.Errorf("uv pip install project failed: %w", err)
			}
		}

		if _, _, ok := probePythonExecutable(ctx, pyBin); !ok {
			return out.String(), errors.New("prepared virtual environment python failed health check")
		}
		_ = writeStateStamp(absDir, RuntimePython, pythonDepsHash(absDir))
		return "", nil
	}

	pyHost, _, err := findValidPython(ctx)
	if err != nil {
		return out.String(), err
	}

	if dirExists(venvDir) {
		_ = os.RemoveAll(venvDir)
	}
	if onLine != nil {
		onLine(pyHost + " -m venv " + venvDir)
	}
	if err := runStep(pyHost, "-m", "venv", venvDir); err != nil {
		return out.String(), fmt.Errorf("python venv failed: %w", err)
	}

	pyBin := VenvPythonPath(absDir)
	if !fileExists(pyBin) {
		return out.String(), fmt.Errorf("virtual environment python not found at %s", pyBin)
	}

	if hasReq {
		if onLine != nil {
			onLine("python -m pip install -r requirements.txt")
		}
		if err := runStep(pyBin, "-m", "pip", "install", "--disable-pip-version-check", "--progress-bar", "off", "-r", reqFile); err != nil {
			return out.String(), fmt.Errorf("pip install failed: %w", err)
		}
	} else if hasPyproj {
		if onLine != nil {
			onLine("python -m pip install .")
		}
		if err := runStep(pyBin, "-m", "pip", "install", "--disable-pip-version-check", "--progress-bar", "off", "."); err != nil {
			return out.String(), fmt.Errorf("pip install project failed: %w", err)
		}
	}

	if _, _, ok := probePythonExecutable(ctx, pyBin); !ok {
		return out.String(), errors.New("prepared virtual environment python failed health check")
	}
	_ = writeStateStamp(absDir, RuntimePython, pythonDepsHash(absDir))
	return "", nil
}

func (p *PythonProvider) ResolveCommand(dir string, entry string, rawCommand []string) ([]string, error) {
	pyExe := ""
	venvPy := VenvPythonPath(dir)
	if fileExists(venvPy) {
		absPy, err := filepath.Abs(venvPy)
		if err == nil {
			pyExe = absPy
		} else {
			pyExe = venvPy
		}
	} else if hostPy, _, err := findValidPython(context.Background()); err == nil {
		pyExe = hostPy
	}

	if strings.TrimSpace(entry) != "" {
		if pyExe == "" {
			return nil, errors.New("python runtime is not available")
		}
		return []string{pyExe, entry}, nil
	}

	if len(rawCommand) == 0 {
		return nil, errors.New("plugin command and entry are both empty")
	}

	out := make([]string, len(rawCommand))
	copy(out, rawCommand)
	if IsPythonCommand(out) {
		if pyExe == "" {
			return nil, errors.New("python runtime is not available")
		}
		if strings.EqualFold(strings.TrimSuffix(filepath.Base(out[0]), ".exe"), "py") && len(out) > 1 && strings.HasPrefix(out[1], "-3") {
			out = append([]string{pyExe}, out[2:]...)
		} else {
			out[0] = pyExe
		}
	}
	return out, nil
}
