package runner

import (
	"strings"
	"testing"
)

func TestBuildSubprocessEnvStripsPythonPrefixAndSetsUTF8(t *testing.T) {
	base := []string{
		"PATH=/usr/bin",
		"PYTHONHOME=/broken/prefix",
		"PythonPath=/stale/lib",
		"PYTHONIOENCODING=cp936",
		"NO_PROXY=old",
	}
	extra := map[string]string{
		"HTTP_PROXY": "http://127.0.0.1:7890",
		"NO_PROXY":   "localhost,127.0.0.1",
	}
	env := BuildSubprocessEnv(base, extra)

	joined := make(map[string]string)
	for _, item := range env {
		k, v, ok := strings.Cut(item, "=")
		if ok {
			joined[strings.ToUpper(k)] = v
		}
	}

	if _, exists := joined["PYTHONHOME"]; exists {
		t.Fatal("expected PYTHONHOME to be stripped")
	}
	if _, exists := joined["PYTHONPATH"]; exists {
		t.Fatal("expected PYTHONPATH to be stripped")
	}
	if joined["PYTHONUTF8"] != "1" {
		t.Fatalf("expected PYTHONUTF8=1, got %q", joined["PYTHONUTF8"])
	}
	if joined["PYTHONIOENCODING"] != "utf-8" {
		t.Fatalf("expected PYTHONIOENCODING=utf-8, got %q", joined["PYTHONIOENCODING"])
	}
	if joined["HTTP_PROXY"] != "http://127.0.0.1:7890" {
		t.Fatalf("expected HTTP_PROXY set, got %q", joined["HTTP_PROXY"])
	}
	if joined["NO_PROXY"] != "localhost,127.0.0.1" {
		t.Fatalf("expected NO_PROXY overridden cleanly, got %q", joined["NO_PROXY"])
	}
}
