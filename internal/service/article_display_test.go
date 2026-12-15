package service

import (
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
)

func TestResolveArticleDisplay(t *testing.T) {
	item := model.ScraperResult{
		Title:             "Orig Title",
		Summary:           "Orig Summary",
		Content:           "<p>Orig Full Content</p>",
		AITitle:           "AI精炼标题",
		AISummary:         "AI提炼摘要",
		TranslatedTitle:   "Translated Headline",
		TranslatedSummary: "Translated Summary Body",
	}

	raw := ResolveArticleDisplay(item, false, false, false, false)
	if raw.Title != "Orig Title" || raw.Content != "<p>Orig Full Content</p>" || raw.ContentReplaced {
		t.Fatalf("unexpected original resolution: %+v", raw)
	}

	ai := ResolveArticleDisplay(item, true, false, true, false)
	if ai.Title != "AI精炼标题" || ai.Content != "AI提炼摘要" || ai.Summary != "AI提炼摘要" || !ai.ContentReplaced {
		t.Fatalf("unexpected AI resolution: %+v", ai)
	}

	tr := ResolveArticleDisplay(item, true, true, true, true)
	if tr.Title != "Translated Headline" || tr.Content != "Translated Summary Body" || !tr.ContentReplaced {
		t.Fatalf("unexpected translated resolution: %+v", tr)
	}

	emptyFallback := ResolveArticleDisplay(model.ScraperResult{
		Title:   "Only Original",
		Summary: "Sum",
		Content: "Full",
	}, true, true, true, true)
	if emptyFallback.Title != "Only Original" || emptyFallback.Content != "Full" || emptyFallback.ContentReplaced {
		t.Fatalf("expected fallback to original when AI fields empty, got %+v", emptyFallback)
	}
}
