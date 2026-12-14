package theme

import (
	"strings"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
)

func TestPushRendererBuiltinThemes(t *testing.T) {
	reg := NewRegistry(t.TempDir(), nil)
	if err := reg.ReloadAll(); err != nil {
		t.Fatalf("reload failed: %v", err)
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

	for _, id := range []string{"push_classic", "push_modern"} {
		res, err := pr.Render(id, "Utopia Daily", "Morning Brief", articles, nil)
		if err != nil {
			t.Fatalf("render %s failed: %v", id, err)
		}
		if !strings.Contains(res.HTML, "Breaking News Item") {
			t.Fatalf("expected title in HTML for %s", id)
		}
		if !strings.Contains(res.Markdown, "Breaking News Item") {
			t.Fatalf("expected title in Markdown for %s", id)
		}
		if !strings.Contains(res.Text, "Breaking News Item") {
			t.Fatalf("expected title in Text for %s", id)
		}
	}
}
