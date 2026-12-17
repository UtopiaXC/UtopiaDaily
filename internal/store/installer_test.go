package store

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func buildTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCompareVersion(t *testing.T) {
	if CompareVersion("1.2.0", "1.1.9") <= 0 {
		t.Fatalf("expected 1.2.0 > 1.1.9")
	}
	if CompareVersion("v0.2.0", "0.2.0") != 0 {
		t.Fatalf("expected v0.2.0 == 0.2.0")
	}
	if CompareVersion("0.1.0", "0.2.0") >= 0 {
		t.Fatalf("expected 0.1.0 < 0.2.0")
	}
}

func TestZipPathTraversalRejected(t *testing.T) {
	badZip := buildTestZip(t, map[string]string{
		"../../evil.txt": "pwned",
		"manifest.json":  `{"id":"demo","kind":"scraper"}`,
	})
	err := extractZip(badZip, t.TempDir())
	if err == nil {
		t.Fatalf("expected path traversal error")
	}
}

func TestDownloadAndInstallZipSuccess(t *testing.T) {
	archive := buildTestZip(t, map[string]string{
		"demo_scraper/manifest.json": `{"id":"demo_scraper","kind":"scraper","version":"1.0.0"}`,
		"demo_scraper/main.py":       `print("{}")`,
	})
	sum := sha256.Sum256(archive)
	shaHex := hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer srv.Close()

	inst := NewInstaller()
	target := filepath.Join(t.TempDir(), "demo_scraper")
	gotSHA, err := inst.DownloadAndInstall(context.Background(), srv.URL+"/demo.zip", shaHex, "demo_scraper", KindScraper, target)
	if err != nil {
		t.Fatalf("unexpected install error: %v", err)
	}
	if gotSHA != shaHex {
		t.Fatalf("sha mismatch: got %s want %s", gotSHA, shaHex)
	}
	if _, err := os.Stat(filepath.Join(target, "main.py")); err != nil {
		t.Fatalf("expected main.py installed: %v", err)
	}
}

func TestCacheBusterAndBypassHeaders(t *testing.T) {
	if !isCDNCacheHost("raw.githubusercontent.com") || isCDNCacheHost("example.com") {
		t.Fatalf("unexpected CDN host detection")
	}
	signed := "https://objects.githubusercontent.com/pkg.zip?X-Amz-Signature=abc123"
	if got := appendCacheBusterURL(signed); got != signed {
		t.Fatalf("signed URL must not be modified, got %s", got)
	}

	var gotCB, gotCC string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCB = r.URL.Query().Get("_cb")
		gotCC = r.Header.Get("Cache-Control")
		_, _ = w.Write([]byte(`{"schema_version":1,"items":[]}`))
	}))
	defer srv.Close()

	inst := NewInstaller()
	if _, err := inst.FetchIndexWithOptions(context.Background(), srv.URL+"/store.json", true); err != nil {
		t.Fatalf("FetchIndexWithOptions failed: %v", err)
	}
	if gotCB == "" || gotCC != "no-cache" {
		t.Fatalf("expected _cb query and Cache-Control: no-cache header, got cb=%q cc=%q", gotCB, gotCC)
	}
}
