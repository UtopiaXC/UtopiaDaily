package pushers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

func NewDefaultHTTPClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second}
}

func ResolvePushTitle(payload module.PushPayload) string {
	if payload.Rendered != nil && strings.TrimSpace(payload.Rendered.Subject) != "" {
		return strings.TrimSpace(payload.Rendered.Subject)
	}
	if strings.TrimSpace(payload.Title) != "" {
		return strings.TrimSpace(payload.Title)
	}
	return "Utopia Daily"
}

func ResolvePushMarkdown(payload module.PushPayload) string {
	if payload.Rendered != nil && strings.TrimSpace(payload.Rendered.Markdown) != "" {
		return strings.TrimSpace(payload.Rendered.Markdown)
	}
	var b strings.Builder
	title := ResolvePushTitle(payload)
	b.WriteString("### ")
	b.WriteString(title)
	b.WriteString("\n\n")
	if len(payload.Articles) == 0 {
		b.WriteString("No articles matched.")
		return b.String()
	}
	for idx, a := range payload.Articles {
		b.WriteString(fmt.Sprintf("%d. **%s**", idx+1, strings.TrimSpace(a.Title)))
		if a.SourceName != "" {
			b.WriteString(" · ")
			b.WriteString(strings.TrimSpace(a.SourceName))
		}
		b.WriteString("\n")
		if len(a.Tags) > 0 {
			b.WriteString("Tags: ")
			b.WriteString(strings.Join(a.Tags, ", "))
			b.WriteString("\n")
		}
		summary := strings.TrimSpace(a.Summary)
		if summary != "" {
			b.WriteString("> ")
			b.WriteString(summary)
			b.WriteString("\n")
		}
		if strings.TrimSpace(a.ExternalURL) != "" {
			b.WriteString(strings.TrimSpace(a.ExternalURL))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func ResolvePushText(payload module.PushPayload) string {
	if payload.Rendered != nil && strings.TrimSpace(payload.Rendered.Text) != "" {
		return strings.TrimSpace(payload.Rendered.Text)
	}
	var b strings.Builder
	b.WriteString(ResolvePushTitle(payload))
	b.WriteString("\n\n")
	for idx, a := range payload.Articles {
		b.WriteString(fmt.Sprintf("%d. %s", idx+1, strings.TrimSpace(a.Title)))
		if a.SourceName != "" {
			b.WriteString(" [")
			b.WriteString(strings.TrimSpace(a.SourceName))
			b.WriteString("]")
		}
		b.WriteString("\n")
		if s := strings.TrimSpace(a.Summary); s != "" {
			b.WriteString(s)
			b.WriteString("\n")
		}
		if u := strings.TrimSpace(a.ExternalURL); u != "" {
			b.WriteString(u)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func SplitRunes(text string, maxRunes int) []string {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil
	}
	if maxRunes <= 0 {
		return []string{s}
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return []string{s}
	}
	var chunks []string
	for len(runes) > 0 {
		end := maxRunes
		if end > len(runes) {
			end = len(runes)
		} else {
			for i := end - 1; i > maxRunes/2; i-- {
				if runes[i] == '\n' {
					end = i + 1
					break
				}
			}
		}
		chunks = append(chunks, strings.TrimSpace(string(runes[:end])))
		runes = runes[end:]
	}
	return chunks
}

func SplitBytes(text string, maxBytes int) []string {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil
	}
	if maxBytes <= 0 || len(s) <= maxBytes {
		return []string{s}
	}
	var chunks []string
	for len(s) > 0 {
		if len(s) <= maxBytes {
			chunks = append(chunks, strings.TrimSpace(s))
			break
		}
		cut := maxBytes
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		if idx := strings.LastIndexByte(s[:cut], '\n'); idx > maxBytes/2 {
			cut = idx + 1
		}
		chunks = append(chunks, strings.TrimSpace(s[:cut]))
		s = strings.TrimSpace(s[cut:])
	}
	return chunks
}

func PostJSON(ctx context.Context, client *http.Client, targetURL string, headers map[string]string, body any) ([]byte, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSpace(targetURL), bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBody, fmt.Errorf("http status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return respBody, nil
}

func TestPushResult(err error, okDetail string) module.TestResult {
	if err != nil {
		return module.TestResult{
			Success:    false,
			MessageKey: "module.test.failed",
			Detail:     err.Error(),
		}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     okDetail,
	}
}
