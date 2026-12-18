package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
)

func TestPushRendererBuiltinThemes(t *testing.T) {
	reg := NewRegistry(t.TempDir(), nil)
	if err := reg.ReloadAll(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if _, ok := reg.Get("push_modern"); ok {
		t.Fatalf("expected push_modern to be extracted out of core built-ins")
	}
	if _, ok := reg.Get("modern"); ok {
		t.Fatalf("expected modern newspaper theme to be extracted out of core built-ins")
	}
	if _, ok := reg.Get("feed"); ok {
		t.Fatalf("expected feed newspaper theme to be extracted out of core built-ins")
	}
	classic, ok := reg.Get("classic")
	if !ok || classic.Version != "0.0.1" {
		t.Fatalf("expected builtin classic theme at version 0.0.1, got %+v ok=%v", classic, ok)
	}
	pr := NewPushRenderer(reg)
	articles := []mailer.DigestArticle{
		{
			Title:       "**Breaking** News Item",
			Summary:     "Summary text here",
			SourceName:  "HN",
			Author:      "alice",
			ExternalURL: "https://example.com/1",
			PublishedAt: "2026-12-14 08:00",
		},
	}

	res, err := pr.Render("push_classic", "Utopia Daily", "Morning Brief", articles, nil)
	if err != nil {
		t.Fatalf("render push_classic failed: %v", err)
	}
	if !strings.Contains(res.HTML, "Breaking News Item") {
		t.Fatalf("expected title in HTML for push_classic")
	}
	if !strings.Contains(res.Markdown, "Breaking News Item") {
		t.Fatalf("expected title in Markdown for push_classic")
	}
	if !strings.Contains(res.Text, "Breaking News Item") {
		t.Fatalf("expected title in Text for push_classic")
	}
}

func TestPushRendererExternalThemeFromDir(t *testing.T) {
	themesDir := t.TempDir()
	extDir := filepath.Join(themesDir, "push", "push_modern")
	if err := os.MkdirAll(extDir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"push_modern","kind":"push_theme","name":"Modern","version":"0.0.1","formats":["html","markdown","text"],"configs":[{"key":"header_bg","type":"string","default_value":"#0f172a"},{"key":"accent_color","type":"string","default_value":"#2563eb"},{"key":"show_summary","type":"bool","default_value":"true"}]}`
	if err := os.WriteFile(filepath.Join(extDir, "manifest.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(extDir, "template.html"), []byte("<h1>{{.DigestTitle}}</h1>{{range .Articles}}<p>{{stripMarkdown .Title}}</p>{{end}}"), 0644)
	_ = os.WriteFile(filepath.Join(extDir, "template.md"), []byte("## {{.DigestTitle}}\n{{range .Articles}}- {{stripMarkdown .Title}}\n{{end}}"), 0644)
	_ = os.WriteFile(filepath.Join(extDir, "template.txt"), []byte("{{.DigestTitle}}\n{{range .Articles}}{{stripMarkdown .Title}}\n{{end}}"), 0644)

	reg := NewRegistry(themesDir, nil)
	if err := reg.ReloadAll(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	pr := NewPushRenderer(reg)
	res, err := pr.Render("push_modern", "Utopia Daily", "Morning Brief", []mailer.DigestArticle{{Title: "External Item"}}, nil)
	if err != nil {
		t.Fatalf("render external push_modern failed: %v", err)
	}
	if !strings.Contains(res.HTML, "External Item") || !strings.Contains(res.Markdown, "External Item") {
		t.Fatalf("expected external push theme render output, got %+v", res)
	}
}

func TestPushRendererMultiSourceAnchorGrouping(t *testing.T) {
	reg := NewRegistry(t.TempDir(), nil)
	if err := reg.ReloadAll(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	pr := NewPushRenderer(reg)
	articles := []mailer.DigestArticle{
		{Title: "Item A1", SourceName: "Source Alpha", ExternalURL: "https://a.test/1"},
		{Title: "Item B1", SourceName: "Source Beta", ExternalURL: "https://b.test/1"},
		{Title: "Item A2", SourceName: "Source Alpha", ExternalURL: "https://a.test/2"},
	}

	res, err := pr.Render("push_classic", "Utopia Daily", "Digest", articles, nil)
	if err != nil {
		t.Fatalf("render push_classic failed: %v", err)
	}
	if !strings.Contains(res.HTML, `href="#ud-src-0"`) || !strings.Contains(res.HTML, `href="#ud-src-1"`) {
		t.Fatalf("expected source anchor navigation pills in HTML, got:\n%s", res.HTML)
	}
	if !strings.Contains(res.HTML, `<details open id="ud-src-0"`) || !strings.Contains(res.HTML, "Source Alpha") {
		t.Fatalf("expected collapsible source group in HTML")
	}
}
