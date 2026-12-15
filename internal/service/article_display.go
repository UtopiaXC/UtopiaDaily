package service

import (
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
)

type ResolvedArticleDisplay struct {
	Title           string
	Summary         string
	Content         string
	ContentReplaced bool
}

// ResolveArticleDisplay picks the display title, summary, and body content for an article
// based on AI title/summary replacement flags and optional translated text preferences.
func ResolveArticleDisplay(r model.ScraperResult, useAITitle, useTransTitle, useAISummary, useTransSummary bool) ResolvedArticleDisplay {
	out := ResolvedArticleDisplay{
		Title:   r.Title,
		Summary: r.Summary,
		Content: r.Content,
	}

	if useAITitle {
		if useTransTitle && strings.TrimSpace(r.TranslatedTitle) != "" {
			out.Title = strings.TrimSpace(r.TranslatedTitle)
		} else if strings.TrimSpace(r.AITitle) != "" {
			out.Title = strings.TrimSpace(r.AITitle)
		}
	} else if useTransTitle && strings.TrimSpace(r.TranslatedTitle) != "" {
		out.Title = strings.TrimSpace(r.TranslatedTitle)
	}

	if useAISummary {
		var aiText string
		if useTransSummary && strings.TrimSpace(r.TranslatedSummary) != "" {
			aiText = strings.TrimSpace(r.TranslatedSummary)
		} else if strings.TrimSpace(r.AISummary) != "" {
			aiText = strings.TrimSpace(r.AISummary)
		}
		if aiText != "" {
			out.Summary = aiText
			out.Content = aiText
			out.ContentReplaced = true
		}
	} else if useTransSummary && strings.TrimSpace(r.TranslatedSummary) != "" {
		aiText := strings.TrimSpace(r.TranslatedSummary)
		out.Summary = aiText
		out.Content = aiText
		out.ContentReplaced = true
	}

	return out
}
