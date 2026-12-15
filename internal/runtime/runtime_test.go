package runtime

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"
)

func TestNormalizeAndInferRuntime(t *testing.T) {
	mgr := NewDefaultManager()

	if got := NormalizeRuntimeID("js"); got != RuntimeNode {
		t.Fatalf("expected node for js, got %s", got)
	}
	if got := NormalizeRuntimeID("ts"); got != RuntimeTypeScript {
		t.Fatalf("expected typescript for ts, got %s", got)
	}
	if got := NormalizeRuntimeID("py"); got != RuntimePython {
		t.Fatalf("expected python for py, got %s", got)
	}

	tmp := t.TempDir()
	if got := mgr.InferRuntime(tmp, "", "index.ts", nil); got != RuntimeTypeScript {
		t.Fatalf("expected typescript from entry, got %s", got)
	}
	if got := mgr.InferRuntime(tmp, "", "", []string{"node", "index.js"}); got != RuntimeNode {
		t.Fatalf("expected node from command, got %s", got)
	}
	if got := mgr.InferRuntime(tmp, "", "", []string{"python3", "main.py"}); got != RuntimePython {
		t.Fatalf("expected python from command, got %s", got)
	}

	if err := os.WriteFile(filepath.Join(tmp, "package.json"), []byte(`{"name":"x"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if got := mgr.InferRuntime(tmp, "", "", nil); got != RuntimeNode {
		t.Fatalf("expected node from package.json, got %s", got)
	}
}

func TestPythonWindowsAppsDetection(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("windows-specific AppExecAlias check")
	}
	stub := `C:\Users\Alice\AppData\Local\Microsoft\WindowsApps\python3.exe`
	if !IsWindowsStoreAlias(stub) {
		t.Fatalf("expected %s to be detected as WindowsApps alias", stub)
	}
	real := `C:\Users\Alice\AppData\Local\Programs\Python\Python312\python.exe`
	if IsWindowsStoreAlias(real) {
		t.Fatalf("did not expect %s to be flagged as WindowsApps alias", real)
	}
}

func TestVenvPathAndStateStamp(t *testing.T) {
	tmp := t.TempDir()
	reqPath := filepath.Join(tmp, "requirements.txt")
	if err := os.WriteFile(reqPath, []byte("requests==2.32.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	pyProv := NewPythonProvider()
	if pyProv.IsEnvReady(tmp) {
		t.Fatalf("expected venv not ready initially")
	}

	venvPy := VenvPythonPath(tmp)
	if err := os.MkdirAll(filepath.Dir(venvPy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(venvPy, []byte("stub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeStateStamp(tmp, RuntimePython, pythonDepsHash(tmp)); err != nil {
		t.Fatal(err)
	}
	if !pyProv.IsEnvReady(tmp) {
		t.Fatalf("expected venv ready when executable and matching hash exist")
	}

	// Mutating requirements.txt should invalidate readiness
	if err := os.WriteFile(reqPath, []byte("requests==2.32.3\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if pyProv.IsEnvReady(tmp) {
		t.Fatalf("expected venv ready=false after requirements.txt changed")
	}
}

func TestPythonResolveCommandWithoutVenv(t *testing.T) {
	if _, _, err := findValidPython(t.Context()); err != nil {
		t.Skip("no host Python available in test environment")
	}
	tmp := t.TempDir()
	mainPy := filepath.Join(tmp, "main.py")
	if err := os.WriteFile(mainPy, []byte("print('ok')\n"), 0644); err != nil {
		t.Fatal(err)
	}
	pyProv := NewPythonProvider()
	if _, err := pyProv.PrepareEnv(t.Context(), tmp, nil); err != nil {
		t.Fatalf("PrepareEnv failed: %v", err)
	}
	if !pyProv.IsEnvReady(tmp) {
		t.Fatal("expected IsEnvReady=true after PrepareEnv")
	}
	cmd, err := pyProv.ResolveCommand(tmp, "main.py", nil)
	if err != nil {
		t.Fatalf("ResolveCommand failed: %v", err)
	}
	if len(cmd) != 2 || cmd[1] != "main.py" {
		t.Fatalf("unexpected resolved command: %v", cmd)
	}
	if !fileExists(cmd[0]) {
		t.Fatalf("resolved python executable does not exist: %s", cmd[0])
	}
}

func TestParseNodeVersion(t *testing.T) {
	maj, min := parseNodeVersion("v22.12.0\n")
	if maj != 22 || min != 12 {
		t.Fatalf("expected 22.12, got %d.%d", maj, min)
	}
	if !nodeSupportsNativeTS(22, 6) {
		t.Fatalf("expected 22.6 to support native TS")
	}
	if nodeSupportsNativeTS(20, 18) {
		t.Fatalf("did not expect 20.18 to support native TS")
	}
}

func TestStateStampPlatformMismatchInvalidatesReady(t *testing.T) {
	tmp := t.TempDir()
	reqPath := filepath.Join(tmp, "requirements.txt")
	if err := os.WriteFile(reqPath, []byte("requests==2.32.0\n"), 0644); err != nil {
		t.Fatal(err)
	}
	venvPy := VenvPythonPath(tmp)
	if err := os.MkdirAll(filepath.Dir(venvPy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(venvPy, []byte("stub"), 0755); err != nil {
		t.Fatal(err)
	}

	pyProv := NewPythonProvider()
	if err := writeStateStamp(tmp, RuntimePython, pythonDepsHash(tmp)); err != nil {
		t.Fatal(err)
	}
	if !pyProv.IsEnvReady(tmp) {
		t.Fatalf("expected venv ready for current platform")
	}

	foreignStamp := `{"runtime":"python","deps_hash":"` + pythonDepsHash(tmp) + `","platform":"foreignos/foreignarch"}`
	if err := os.WriteFile(filepath.Join(tmp, stateFileName), []byte(foreignStamp), 0644); err != nil {
		t.Fatal(err)
	}
	if pyProv.IsEnvReady(tmp) {
		t.Fatalf("expected venv ready=false when platform in state stamp differs from host platform")
	}
}
