package store

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

const (
	maxIndexBytes   = 4 * 1024 * 1024
	maxArchiveBytes = 50 * 1024 * 1024
)

type Installer struct {
	httpClient *http.Client
}

func NewInstaller() *Installer {
	return &Installer{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func ValidateHTTPURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("only http and https URLs are supported")
	}
	if u.Host == "" {
		return errors.New("URL missing host")
	}
	return nil
}

func (in *Installer) FetchIndex(ctx context.Context, indexURL string) (*StoreIndex, error) {
	return in.FetchIndexWithOptions(ctx, indexURL, false)
}

func (in *Installer) FetchIndexWithOptions(ctx context.Context, indexURL string, bypassCache bool) (*StoreIndex, error) {
	if err := ValidateHTTPURL(indexURL); err != nil {
		return nil, err
	}
	body, err := in.fetchBytesHTTPWithOptions(ctx, indexURL, maxIndexBytes, "store index", bypassCache)
	if err != nil {
		return nil, err
	}
	var idx StoreIndex
	if err := json.Unmarshal(body, &idx); err != nil {
		return nil, fmt.Errorf("invalid store index JSON: %w", err)
	}
	if idx.SchemaVersion <= 0 {
		idx.SchemaVersion = 1
	}
	return &idx, nil
}

func isCDNCacheHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	switch h {
	case "raw.githubusercontent.com",
		"gist.githubusercontent.com",
		"cdn.jsdelivr.net",
		"fastly.jsdelivr.net",
		"gcore.jsdelivr.net":
		return true
	default:
		return false
	}
}

func appendCacheBusterURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	rawQuery := u.RawQuery
	lowerQuery := strings.ToLower(rawQuery)
	if strings.Contains(lowerQuery, "x-amz-") ||
		strings.Contains(lowerQuery, "signature=") ||
		strings.Contains(lowerQuery, "ossaccesskeyid=") {
		return rawURL
	}
	q := u.Query()
	q.Set("_cb", strconv.FormatInt(time.Now().UnixMilli(), 10))
	u.RawQuery = q.Encode()
	return u.String()
}

func (in *Installer) fetchBytesHTTP(ctx context.Context, rawURL string, limit int64, label string) ([]byte, error) {
	return in.fetchBytesHTTPWithOptions(ctx, rawURL, limit, label, false)
}

func (in *Installer) fetchBytesHTTPWithOptions(ctx context.Context, rawURL string, limit int64, label string, bypassCache bool) ([]byte, error) {
	targetURL := rawURL
	if parsed, err := url.Parse(rawURL); err == nil {
		if bypassCache || isCDNCacheHost(parsed.Host) {
			targetURL = appendCacheBusterURL(rawURL)
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "UtopiaDaily-Store/1.0")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	client := netutil.NewHTTPClientWithContext(ctx, 60*time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s returned HTTP %d", label, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%s exceeds size limit", label)
	}
	return body, nil
}

type manifestHeader struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Version string `json:"version"`
}

func (in *Installer) DownloadAndInstall(
	ctx context.Context,
	downloadURL string,
	expectedSHA256 string,
	expectedID string,
	expectedKind string,
	targetDir string,
) (string, error) {
	if err := ValidateHTTPURL(downloadURL); err != nil {
		return "", err
	}
	if !IsValidKind(expectedKind) {
		return "", fmt.Errorf("invalid package kind: %s", expectedKind)
	}
	if !isSafeSingleSegment(expectedID) {
		return "", errors.New("invalid package id")
	}

	archiveBytes, err := in.fetchBytesHTTPWithOptions(ctx, downloadURL, maxArchiveBytes, "archive download", true)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(archiveBytes)
	actualSHA := hex.EncodeToString(sum[:])
	if trimmed := strings.ToLower(strings.TrimSpace(expectedSHA256)); trimmed != "" && actualSHA != trimmed {
		return "", fmt.Errorf("sha256 mismatch: expected %s, got %s", trimmed, actualSHA)
	}

	tmpStage, err := os.MkdirTemp("", "utd-store-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmpStage) }()

	if err := extractArchive(downloadURL, archiveBytes, tmpStage); err != nil {
		return "", err
	}

	pkgRoot, err := locatePackageRoot(tmpStage)
	if err != nil {
		return "", err
	}

	if err := validateManifest(pkgRoot, expectedID, expectedKind); err != nil {
		return "", err
	}

	if err := replaceDirectoryAtomic(pkgRoot, targetDir); err != nil {
		return "", err
	}
	return actualSHA, nil
}

func SafeUninstall(baseDir, packageID string) error {
	if !isSafeSingleSegment(packageID) {
		return errors.New("invalid package id")
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return err
	}
	target := filepath.Join(absBase, packageID)
	if !strings.HasPrefix(target, absBase+string(filepath.Separator)) {
		return errors.New("unsafe target path")
	}
	return os.RemoveAll(target)
}

func isSafeSingleSegment(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || id == "." || id == ".." {
		return false
	}
	return !strings.ContainsAny(id, `/\:*?"<>|`)
}

func extractArchive(sourceURL string, data []byte, destDir string) error {
	lowerURL := strings.ToLower(strings.Split(sourceURL, "?")[0])
	// Detect zip magic bytes PK\x03\x04 or .zip suffix
	if strings.HasSuffix(lowerURL, ".zip") || (len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 0x03 && data[3] == 0x04) {
		return extractZip(data, destDir)
	}
	if strings.HasSuffix(lowerURL, ".tar.gz") || strings.HasSuffix(lowerURL, ".tgz") || (len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b) {
		return extractTarGz(data, destDir)
	}
	return errors.New("unsupported archive format, expected .zip or .tar.gz")
}

func extractZip(data []byte, destDir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip archive: %w", err)
	}
	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	for _, f := range r.File {
		if f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are not permitted in store packages: %s", f.Name)
		}
		target, err := safeJoin(absDest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, io.LimitReader(rc, maxArchiveBytes))
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func extractTarGz(data []byte, destDir string) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar entry: %w", err)
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			return fmt.Errorf("links are not permitted in store packages: %s", hdr.Name)
		}
		target, err := safeJoin(absDest, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(out, io.LimitReader(tr, maxArchiveBytes))
			_ = out.Close()
			if copyErr != nil {
				return copyErr
			}
		}
	}
	return nil
}

func safeJoin(absDest, entryName string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(entryName))
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("illegal archive path: %s", entryName)
	}
	target := filepath.Join(absDest, clean)
	if target != absDest && !strings.HasPrefix(target, absDest+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes extraction root: %s", entryName)
	}
	return target, nil
}

func locatePackageRoot(stageDir string) (string, error) {
	if _, err := os.Stat(filepath.Join(stageDir, "manifest.json")); err == nil {
		return stageDir, nil
	}
	entries, err := os.ReadDir(stageDir)
	if err != nil {
		return "", err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), "__MACOSX") {
			dirs = append(dirs, filepath.Join(stageDir, e.Name()))
		}
	}
	if len(dirs) == 1 {
		if _, err := os.Stat(filepath.Join(dirs[0], "manifest.json")); err == nil {
			return dirs[0], nil
		}
	}
	return "", errors.New("manifest.json not found in package archive")
}

func validateManifest(pkgRoot, expectedID, expectedKind string) error {
	raw, err := os.ReadFile(filepath.Join(pkgRoot, "manifest.json"))
	if err != nil {
		return err
	}
	var hdr manifestHeader
	if err := json.Unmarshal(raw, &hdr); err != nil {
		return fmt.Errorf("invalid manifest.json: %w", err)
	}
	if strings.TrimSpace(hdr.ID) != expectedID {
		return fmt.Errorf("manifest id %q does not match expected %q", hdr.ID, expectedID)
	}
	actualKind := strings.ToLower(strings.TrimSpace(hdr.Kind))
	if actualKind == "newspaper" {
		actualKind = KindNewspaperTheme
	} else if actualKind == "push" && (expectedKind == KindPushTheme) {
		actualKind = KindPushTheme
	}
	if actualKind != expectedKind {
		return fmt.Errorf("manifest kind %q does not match expected %q", hdr.Kind, expectedKind)
	}
	return nil
}

func replaceDirectoryAtomic(srcDir, dstDir string) error {
	absDst, err := filepath.Abs(dstDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(absDst), 0755); err != nil {
		return err
	}
	backupDir := absDst + ".bak"
	_ = os.RemoveAll(backupDir)

	if _, err := os.Stat(absDst); err == nil {
		if err := os.Rename(absDst, backupDir); err != nil {
			return fmt.Errorf("backup existing package: %w", err)
		}
	}

	if err := copyDirRecursive(srcDir, absDst); err != nil {
		_ = os.RemoveAll(absDst)
		if _, statErr := os.Stat(backupDir); statErr == nil {
			_ = os.Rename(backupDir, absDst)
		}
		return err
	}
	_ = os.RemoveAll(backupDir)
	return nil
}

func copyDirRecursive(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		_ = out.Close()
		return copyErr
	})
}
