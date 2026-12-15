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
	if raw.Title != "Orig Title" || raw.Content != "<p>Orig Full Content</p>" || raw.ShowSummaryBeforeContent {
		t.Fatalf("unexpected original resolution: %+v", raw)
	}

	ai := ResolveArticleDisplay(item, true, false, true, false)
	if ai.Title != "AI精炼标题" || ai.Content != "<p>Orig Full Content</p>" || ai.Summary != "AI提炼摘要" || !ai.ShowSummaryBeforeContent {
		t.Fatalf("unexpected AI resolution: %+v", ai)
	}

	tr := ResolveArticleDisplay(item, true, true, true, true)
	if tr.Title != "Translated Headline" || tr.Content != "<p>Orig Full Content</p>" || tr.Summary != "Translated Summary Body" || !tr.ShowSummaryBeforeContent {
		t.Fatalf("unexpected translated resolution: %+v", tr)
	}

	emptyFallback := ResolveArticleDisplay(model.ScraperResult{
		Title:   "Only Original",
		Summary: "Sum",
		Content: "Full",
	}, true, true, true, true)
	if emptyFallback.Title != "Only Original" || emptyFallback.Content != "Full" || emptyFallback.ShowSummaryBeforeContent {
		t.Fatalf("expected fallback to original when AI fields empty, got %+v", emptyFallback)
	}

	sameLang := ResolveArticleDisplay(model.ScraperResult{
		Title:              "Orig",
		Content:            "<p>Body</p>",
		AITitle:            "中文标题",
		AISummary:          "中文摘要",
		SourceLanguage:     "zh-CN",
		TranslatedLanguage: "zh_CN",
		TranslatedTitle:    "不应使用",
		TranslatedSummary:  "不应使用",
	}, true, true, true, true)
	if sameLang.Title != "中文标题" || sameLang.Summary != "中文摘要" || sameLang.Content != "<p>Body</p>" {
		t.Fatalf("expected same-language display to skip translation, got %+v", sameLang)
	}
}
