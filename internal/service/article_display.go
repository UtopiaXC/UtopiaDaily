package service

import (
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/classification"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
)

type ResolvedArticleDisplay struct {
	Title                    string
	Summary                  string
	Content                  string
	ShowSummaryBeforeContent bool
}

// ResolveArticleDisplay picks the display title, summary, and body content for an article
// based on AI title/summary preferences and optional translated text preferences.
// When AI summary display is enabled, Content is preserved and ShowSummaryBeforeContent
// indicates that Summary should be rendered as a distinct block before the body.
func ResolveArticleDisplay(r model.ScraperResult, useAITitle, useTransTitle, useAISummary, useTransSummary bool) ResolvedArticleDisplay {
	out := ResolvedArticleDisplay{
		Title:   r.Title,
		Summary: r.Summary,
		Content: r.Content,
	}

	sameLang := classification.IsSameLanguage(r.SourceLanguage, r.TranslatedLanguage)
	transTitle := ""
	transSummary := ""
	if !sameLang {
		transTitle = strings.TrimSpace(r.TranslatedTitle)
		transSummary = strings.TrimSpace(r.TranslatedSummary)
	}

	if useAITitle {
		if useTransTitle && transTitle != "" {
			out.Title = transTitle
		} else if strings.TrimSpace(r.AITitle) != "" {
			out.Title = strings.TrimSpace(r.AITitle)
		}
	} else if useTransTitle && transTitle != "" {
		out.Title = transTitle
	}

	if useAISummary || useTransSummary {
		var aiText string
		if useTransSummary && transSummary != "" {
			aiText = transSummary
		} else if useAISummary && strings.TrimSpace(r.AISummary) != "" {
			aiText = strings.TrimSpace(r.AISummary)
		}
		if aiText != "" {
			out.Summary = aiText
			out.ShowSummaryBeforeContent = true
		}
	}

	return out
}
