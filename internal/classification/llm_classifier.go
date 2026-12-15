package classification

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	llmScriptRegex  = regexp.MustCompile(`(?is)<script.*?>.*?</script>`)
	llmStyleRegex   = regexp.MustCompile(`(?is)<style.*?>.*?</style>`)
	llmCommentRegex = regexp.MustCompile(`(?is)<!--.*?-->`)
	llmBlockRegex   = regexp.MustCompile(`(?i)<(p|div|br|h1|h2|h3|h4|li|article|section)[^>]*>`)
	llmTagRegex     = regexp.MustCompile(`<[^>]+>`)
	llmThinkRegex   = regexp.MustCompile(`(?is)<think>.*?</think>`)
	llmImgMdRegex   = regexp.MustCompile(`!\[.*?\]\(.*?\)`)
	llmLinkMdRegex  = regexp.MustCompile(`\[(.*?)\]\(.*?\)`)
)

type LLMClassifier struct {
	client *http.Client
}

func NewLLMClassifier() *LLMClassifier {
	return &LLMClassifier{
		client: &http.Client{Timeout: 120 * time.Second},
	}
}

func (l *LLMClassifier) Provider() string {
	return "llm"
}

func PresetLLMModels() []string {
	return []string{
		"qwen2.5:0.5b",
		"qwen2.5:3b",
		"qwen3:0.6b",
		"qwen3:4b",
		"qwen3.5:0.8b",
		"qwen3.5:2b",
		"qwen3.5:4b",
		"gemma3:270m",
		"smollm2:360m-instruct-q4_K_S",
	}
}

func CleanContentForLLM(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	cleaned := llmScriptRegex.ReplaceAllString(raw, " ")
	cleaned = llmStyleRegex.ReplaceAllString(cleaned, " ")
	cleaned = llmCommentRegex.ReplaceAllString(cleaned, " ")
	cleaned = llmBlockRegex.ReplaceAllString(cleaned, "\n")
	cleaned = llmTagRegex.ReplaceAllString(cleaned, " ")
	cleaned = llmImgMdRegex.ReplaceAllString(cleaned, " ")
	cleaned = llmLinkMdRegex.ReplaceAllString(cleaned, "$1")
	cleaned = html.UnescapeString(cleaned)

	lines := strings.Split(cleaned, "\n")
	valid := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len([]rune(trimmed)) >= 8 {
			valid = append(valid, trimmed)
		}
	}
	if len(valid) == 0 {
		flat := strings.Join(strings.Fields(cleaned), " ")
		return strings.TrimSpace(flat)
	}
	return strings.Join(valid, "\n")
}

func (l *LLMClassifier) ClassifyItem(ctx context.Context, item InputItem, opts EngineOptions) ([]TagAssignment, error) {
	out, err := l.ClassifyItemWithExtras(ctx, item, opts)
	if err != nil {
		return nil, err
	}
	return out.Tags, nil
}

func DefaultProtocolBaseURL(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "ollama", "":
		return "http://localhost:11434"
	case "openai":
		return "https://api.openai.com/v1"
	case "gemini":
		return "https://generativelanguage.googleapis.com"
	case "claude":
		return "https://api.anthropic.com"
	default:
		return ""
	}
}

func (l *LLMClassifier) ClassifyItemWithExtras(ctx context.Context, item InputItem, opts EngineOptions) (ClassificationOutput, error) {
	protocol := strings.ToLower(strings.TrimSpace(opts.LLMProtocol))
	if protocol == "" {
		protocol = "ollama"
	}
	baseURL := strings.TrimRight(strings.TrimSpace(opts.LLMURL), "/")
	if baseURL == "" {
		baseURL = DefaultProtocolBaseURL(protocol)
	}
	if baseURL == "" {
		return ClassificationOutput{}, errors.New("LLM endpoint URL is required")
	}
	modelName := strings.TrimSpace(opts.LLMModel)
	if modelName == "" {
		modelName = strings.TrimSpace(opts.ModelName)
	}
	if modelName == "" {
		return ClassificationOutput{}, errors.New("LLM model name is required")
	}
	if len(opts.Profile.Groups) == 0 {
		return ClassificationOutput{}, errors.New("no classification groups or tags configured")
	}

	headerTitle, sampled := PrepareClassificationParts(item, opts.MaxInputChars, opts.TruncateStrategy)
	if headerTitle == "" && sampled == "" {
		return ClassificationOutput{}, errors.New("article content is empty")
	}

	systemPrompt, userPrompt := buildLLMPromptsWithOptions(headerTitle, item.SourceName, sampled, opts)
	schema := buildOllamaTaxonomySchemaWithOptions(opts.Profile, opts.TranslateEnabled)

	contentStr, err := l.callLLMChat(ctx, protocol, baseURL, opts.LLMAPIKey, modelName, systemPrompt, userPrompt, schema)
	if err != nil {
		return ClassificationOutput{}, err
	}

	out, err := parseLLMClassificationWithExtras(contentStr, opts)
	if err != nil {
		return ClassificationOutput{}, err
	}

	// Detect original language strictly from the article's original title and sampled body
	out.SourceLanguage = resolveSourceLanguage(out.SourceLanguage, item.Title+"\n"+sampled)

	// Guard against small/medium LLMs drifting into English for ai_title / ai_summary
	if out.SourceLanguage != "" {
		titleMismatch := strings.TrimSpace(out.AITitle) != "" && !isTextInTargetLanguage(out.AITitle, out.SourceLanguage)
		summaryMismatch := strings.TrimSpace(out.AISummary) != "" && !isTextInTargetLanguage(out.AISummary, out.SourceLanguage)
		if titleMismatch && isTextInTargetLanguage(out.TranslatedTitle, out.SourceLanguage) {
			out.AITitle = TruncateByCharOrWordLimit(out.TranslatedTitle, 25)
			titleMismatch = false
		}
		if summaryMismatch && isTextInTargetLanguage(out.TranslatedSummary, out.SourceLanguage) {
			out.AISummary = strings.Join(strings.Fields(out.TranslatedSummary), " ")
			summaryMismatch = false
		}
		if titleMismatch || summaryMismatch {
			if repTitle, repSummary, repErr := l.translateTitleAndSummary(
				ctx, protocol, baseURL, opts.LLMAPIKey, modelName,
				out.AITitle, out.AISummary, out.SourceLanguage, 25, 160,
			); repErr == nil {
				if titleMismatch && strings.TrimSpace(repTitle) != "" {
					out.AITitle = TruncateByCharOrWordLimit(repTitle, 25)
				}
				if summaryMismatch && strings.TrimSpace(repSummary) != "" {
					out.AISummary = strings.Join(strings.Fields(repSummary), " ")
				}
			}
		}
	}

	if opts.TranslateEnabled {
		if IsSameLanguage(out.SourceLanguage, opts.TranslateTarget) {
			// Original language already matches target language; omit redundant translation
			out.TranslatedTitle = ""
			out.TranslatedSummary = ""
		} else {
			tMax := opts.TranslateTitleMaxLen
			if tMax <= 0 {
				tMax = 25
			}
			sMax := opts.TranslateSummaryMaxLen
			if sMax <= 0 {
				sMax = 120
			}
			needTitle := strings.TrimSpace(out.AITitle) != "" && !isTextInTargetLanguage(out.TranslatedTitle, opts.TranslateTarget)
			needSummary := strings.TrimSpace(out.AISummary) != "" && !isTextInTargetLanguage(out.TranslatedSummary, opts.TranslateTarget)
			if needTitle || needSummary {
				if trTitle, trSummary, trErr := l.translateTitleAndSummary(
					ctx, protocol, baseURL, opts.LLMAPIKey, modelName,
					out.AITitle, out.AISummary, opts.TranslateTarget, tMax, sMax,
				); trErr == nil {
					if needTitle && strings.TrimSpace(trTitle) != "" {
						out.TranslatedTitle = TruncateByCharOrWordLimit(trTitle, tMax)
					}
					if needSummary && strings.TrimSpace(trSummary) != "" {
						out.TranslatedSummary = TruncateByCharOrWordLimit(trSummary, sMax)
					}
				}
			}
		}
	}

	return out, nil
}

func buildOllamaTaxonomySchema(profile ProfileSpec) map[string]any {
	return buildOllamaTaxonomySchemaWithOptions(profile, false)
}

func buildOllamaTaxonomySchemaWithOptions(profile ProfileSpec, translateEnabled bool) map[string]any {
	groupProps := make(map[string]any)
	requiredGroups := make([]string, 0, len(profile.Groups))

	for _, g := range profile.Groups {
		tagNames := make([]string, 0, len(g.Tags))
		seen := make(map[string]bool, len(g.Tags))
		for _, t := range g.Tags {
			name := strings.TrimSpace(t.Name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			tagNames = append(tagNames, name)
		}
		if len(tagNames) == 0 {
			continue
		}

		maxItems := len(tagNames)
		switch strings.ToLower(strings.TrimSpace(g.SelectionMode)) {
		case "single":
			maxItems = 1
		case "limit":
			if g.MaxResults > 0 && g.MaxResults < maxItems {
				maxItems = g.MaxResults
			} else if g.MaxResults <= 0 {
				maxItems = 1
			}
		}

		groupProps[g.Name] = map[string]any{
			"type": "object",
			"properties": map[string]any{
				"reason": map[string]any{
					"type": "string",
				},
				"tags": map[string]any{
					"type":     "array",
					"maxItems": maxItems,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"tag": map[string]any{
								"type": "string",
								"enum": tagNames,
							},
							"confidence": map[string]any{
								"type": "number",
							},
						},
						"required":             []string{"tag", "confidence"},
						"additionalProperties": false,
					},
				},
			},
			"required":             []string{"reason", "tags"},
			"additionalProperties": false,
		}
		requiredGroups = append(requiredGroups, g.Name)
	}

	if len(groupProps) == 0 {
		return nil
	}

	topProps := map[string]any{
		"source_lang": map[string]any{"type": "string"},
		"ai_title":    map[string]any{"type": "string"},
		"ai_summary":  map[string]any{"type": "string"},
		"groups": map[string]any{
			"type":                 "object",
			"properties":           groupProps,
			"required":             requiredGroups,
			"additionalProperties": false,
		},
	}
	requiredTop := []string{"source_lang", "ai_title", "ai_summary", "groups"}
	if translateEnabled {
		topProps["translated_title"] = map[string]any{"type": "string"}
		topProps["translated_summary"] = map[string]any{"type": "string"}
		requiredTop = append(requiredTop, "translated_title", "translated_summary")
	}
	return map[string]any{
		"type":                 "object",
		"properties":           topProps,
		"required":             requiredTop,
		"additionalProperties": false,
	}
}

func translateLanguageLabel(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "zh_cn", "zh-cn", "zh":
		return "Simplified Chinese"
	case "zh_tw", "zh-tw":
		return "Traditional Chinese"
	case "en_us", "en-us", "en":
		return "English"
	case "ja", "ja_jp":
		return "Japanese"
	case "ko", "ko_kr":
		return "Korean"
	default:
		if strings.TrimSpace(code) == "" {
			return "Simplified Chinese"
		}
		return strings.TrimSpace(code)
	}
}

func buildLLMPrompts(title, sourceName, sampledBody string, profile ProfileSpec, customPrompt string) (string, string) {
	return buildLLMPromptsWithOptions(title, sourceName, sampledBody, EngineOptions{
		Profile:   profile,
		LLMPrompt: customPrompt,
	})
}

func buildLLMPromptsWithOptions(title, sourceName, sampledBody string, opts EngineOptions) (string, string) {
	profile := opts.Profile
	customPrompt := opts.LLMPrompt
	type exampleTag struct {
		Tag        string  `json:"tag"`
		Confidence float64 `json:"confidence"`
	}
	type exampleGroup struct {
		Reason string       `json:"reason"`
		Tags   []exampleTag `json:"tags"`
	}
	encodeNoEscape := func(v any) string {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(v)
		return strings.TrimSpace(buf.String())
	}

	var exampleSB strings.Builder
	exampleSB.WriteString(`{"source_lang":"<BCP-47 like zh-CN, en, ja>","ai_title":"<5W1H factual news headline <=25 Chinese chars>","ai_summary":"<concise 1-2 sentence factual lead>",`)
	if opts.TranslateEnabled {
		targetLang := translateLanguageLabel(opts.TranslateTarget)
		exampleSB.WriteString(fmt.Sprintf(`"translated_title":"<title in %s>","translated_summary":"<summary in %s>",`, targetLang, targetLang))
	}
	exampleSB.WriteString(`"groups":{`)
	addedExample := 0
	for _, g := range profile.Groups {
		if len(g.Tags) == 0 {
			continue
		}
		if addedExample > 0 {
			exampleSB.WriteByte(',')
		}
		exampleSB.WriteString(encodeNoEscape(g.Name))
		exampleSB.WriteByte(':')
		exampleSB.WriteString(encodeNoEscape(exampleGroup{
			Reason: "<brief reason>",
			Tags: []exampleTag{
				{
					Tag:        fmt.Sprintf("<exact tag name from group %s>", g.Name),
					Confidence: 0.9,
				},
			},
		}))
		addedExample++
	}
	if addedExample == 0 {
		exampleSB.WriteString(`"<exact group name>":{"reason":"<brief reason>","tags":[{"tag":"<exact tag name>","confidence":0.9}]}`)
	}
	exampleSB.WriteString("}}")

	var sb strings.Builder
	sb.WriteString("You are a fast, exact news tagging & summarization engine. Return ONLY valid JSON matching:\n")
	sb.WriteString(exampleSB.String() + "\n\n")
	sb.WriteString("Rules:\n")
	if origLang := DetectTextLanguage(title + "\n" + sampledBody); origLang != "" {
		origLabel := translateLanguageLabel(origLang)
		sb.WriteString(fmt.Sprintf("- CRITICAL: The article is in %s (%s). You MUST write ai_title and ai_summary in %s.\n", origLabel, origLang, origLabel))
	}
	sb.WriteString("- source_lang: BCP-47 language code of the article's original text (e.g. zh-CN, zh-TW, en, ja, ko).\n")
	sb.WriteString("- ai_title: concrete 5W1H news headline (Who + What + Key Fact/Number/Place/Time where present) in the article's original language, strictly <=25 Chinese chars or words; never vague slogans.\n")
	sb.WriteString("- ai_summary: concise 1-2 sentence factual lead with key details and outcome.\n")
	if opts.TranslateEnabled {
		tMax := opts.TranslateTitleMaxLen
		if tMax <= 0 {
			tMax = 25
		}
		sMax := opts.TranslateSummaryMaxLen
		if sMax <= 0 {
			sMax = 120
		}
		targetLang := translateLanguageLabel(opts.TranslateTarget)
		sb.WriteString(fmt.Sprintf("- translated_title (<=%d chars/words) & translated_summary (<=%d chars/words): MUST be in %s. If already in %s, copy ai_title and ai_summary verbatim without shortening; otherwise translate completely into %s.\n", tMax, sMax, targetLang, targetLang, targetLang))
	}
	sb.WriteString("- Classify EVERY group independently using exact Tag names only; never output unlisted names.\n")
	sb.WriteString("- `optional_keywords` are ONLY auxiliary hints, NOT required match conditions; map semantic matches.\n")
	sb.WriteString("- Prefer higher-priority and more specific tags over broader umbrella tags; obey group limits (single=1, limit<=max, multi=all relevant) and omit 0.0 fillers.\n")
	sb.WriteString("- Set confidence in 0.0-1.0.\n")
	if cp := strings.TrimSpace(customPrompt); cp != "" {
		sb.WriteString("\nInstructions: " + cp + "\n")
	}
	sb.WriteString("\nTaxonomy:\n")
	for _, g := range profile.Groups {
		modeDesc := "multi"
		switch strings.ToLower(strings.TrimSpace(g.SelectionMode)) {
		case "single":
			modeDesc = "single:1"
		case "limit":
			maxR := g.MaxResults
			if maxR <= 0 {
				maxR = 1
			}
			modeDesc = fmt.Sprintf("limit:%d", maxR)
		}
		sb.WriteString(fmt.Sprintf("- Group %q [%s]", g.Name, modeDesc))
		if strings.TrimSpace(g.Description) != "" {
			sb.WriteString(": " + strings.TrimSpace(g.Description))
		}
		sb.WriteString("\n")
		for _, t := range g.Tags {
			sb.WriteString(fmt.Sprintf("  * %q", t.Name))
			if t.Priority != 0 {
				sb.WriteString(fmt.Sprintf(" [priority: %d]", t.Priority))
			}
			if strings.TrimSpace(t.Description) != "" {
				sb.WriteString(" — " + strings.TrimSpace(t.Description))
			}
			if len(t.Keywords) > 0 {
				sb.WriteString(" [optional_keywords: " + strings.Join(t.Keywords, ", ") + "]")
			}
			sb.WriteString("\n")
		}
	}

	var userSB strings.Builder
	if strings.TrimSpace(sourceName) != "" {
		userSB.WriteString("Source: " + strings.TrimSpace(sourceName) + "\n")
	}
	if strings.TrimSpace(title) != "" {
		userSB.WriteString("Title: " + strings.TrimSpace(title) + "\n")
	}
	if strings.TrimSpace(sampledBody) != "" {
		userSB.WriteString("\nContent:\n")
		userSB.WriteString(sampledBody)
	}
	return sb.String(), userSB.String()
}

func estimateOllamaNumCtx(systemPrompt, userPrompt string) int {
	totalRunes := utf8.RuneCountInString(systemPrompt) + utf8.RuneCountInString(userPrompt)
	switch {
	case totalRunes > 9000:
		return 16384
	case totalRunes > 4500:
		return 8192
	default:
		return 4096
	}
}

func (l *LLMClassifier) callOllamaChat(ctx context.Context, baseURL, modelName, systemPrompt, userPrompt string, schema map[string]any) (string, error) {
	endpoint := strings.TrimRight(baseURL, "/")
	if !strings.HasSuffix(endpoint, "/api/chat") {
		endpoint += "/api/chat"
	}

	type ollamaAttempt struct {
		useSchema    bool
		includeThink bool
	}

	numCtx := estimateOllamaNumCtx(systemPrompt, userPrompt)
	buildAttempt := func(att ollamaAttempt) ([]byte, error) {
		var formatVal any = "json"
		if att.useSchema && schema != nil {
			formatVal = schema
		}
		payload := map[string]any{
			"model": modelName,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
			"format": formatVal,
			"stream": false,
			"options": map[string]any{
				"temperature": 0.0,
				"num_ctx":     numCtx,
				"num_predict": 1024,
			},
		}
		if att.includeThink {
			payload["think"] = false
		}
		return json.Marshal(payload)
	}

	attempts := []ollamaAttempt{
		{useSchema: false, includeThink: true},
		{useSchema: false, includeThink: false},
	}
	if schema != nil {
		attempts = []ollamaAttempt{
			{useSchema: true, includeThink: true},
			{useSchema: true, includeThink: false},
			{useSchema: false, includeThink: true},
			{useSchema: false, includeThink: false},
		}
	}

	var respBytes []byte
	var status int
	var err error
	for i, att := range attempts {
		respBytes, status, err = l.postJSONPayload(ctx, endpoint, "", func() ([]byte, error) {
			return buildAttempt(att)
		})
		if err == nil {
			break
		}
		if status != http.StatusBadRequest || i == len(attempts)-1 {
			break
		}
		lowerBody := strings.ToLower(string(respBytes))
		if strings.Contains(lowerBody, "not found") || strings.Contains(lowerBody, "does not exist") {
			break
		}
	}
	if err != nil {
		return "", err
	}

	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("invalid ollama response: %w", err)
	}
	if parsed.Error != "" {
		return "", fmt.Errorf("ollama error: %s", parsed.Error)
	}
	return parsed.Message.Content, nil
}

func (l *LLMClassifier) callOpenAIChat(ctx context.Context, baseURL, apiKey, modelName, systemPrompt, userPrompt string) (string, error) {
	endpoint := strings.TrimRight(baseURL, "/")
	switch {
	case strings.HasSuffix(endpoint, "/chat/completions"):
	case strings.HasSuffix(endpoint, "/v1"):
		endpoint += "/chat/completions"
	default:
		endpoint += "/v1/chat/completions"
	}

	buildBody := func(useJSONMode bool) ([]byte, error) {
		payload := map[string]any{
			"model": modelName,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
			"temperature": 0.0,
		}
		if useJSONMode {
			payload["response_format"] = map[string]string{"type": "json_object"}
		}
		return json.Marshal(payload)
	}

	respBytes, status, err := l.postJSON(ctx, endpoint, apiKey, buildBody, true)
	if err != nil && status == http.StatusBadRequest {
		respBytes, _, err = l.postJSON(ctx, endpoint, apiKey, buildBody, false)
	}
	if err != nil {
		return "", err
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("invalid openai response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("openai error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("empty choices from LLM")
	}
	return parsed.Choices[0].Message.Content, nil
}

func (l *LLMClassifier) postJSON(ctx context.Context, endpoint, apiKey string, build func(bool) ([]byte, error), flag bool) ([]byte, int, error) {
	return l.postJSONPayload(ctx, endpoint, apiKey, func() ([]byte, error) {
		return build(flag)
	})
}

func (l *LLMClassifier) postJSONPayload(ctx context.Context, endpoint, apiKey string, build func() ([]byte, error)) ([]byte, int, error) {
	body, err := build()
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		return raw, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return raw, resp.StatusCode, nil
}

type flexFloat struct {
	Value float64
	Set   bool
}

func (f *flexFloat) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		f.Set = false
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var unquoted string
		if err := json.Unmarshal(data, &unquoted); err != nil {
			return err
		}
		s = strings.TrimSpace(unquoted)
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if s == "" {
		f.Set = false
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	f.Value = v
	f.Set = true
	return nil
}

type llmRawTag struct {
	Group      string    `json:"group"`
	GroupName  string    `json:"group_name"`
	Tag        string    `json:"tag"`
	TagName    string    `json:"tag_name"`
	Confidence flexFloat `json:"confidence"`
	Reason     string    `json:"reason"`
}

func extractJSONPayload(rawContent string) string {
	cleaned := llmThinkRegex.ReplaceAllString(rawContent, "")
	cleaned = strings.TrimSpace(cleaned)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	arrStart := strings.IndexByte(cleaned, '[')
	objStart := strings.IndexByte(cleaned, '{')
	useArray := false
	if arrStart >= 0 && (objStart < 0 || arrStart < objStart) {
		after := strings.TrimLeft(cleaned[arrStart+1:], " \t\r\n")
		if len(after) > 0 && (after[0] == '{' || after[0] == '"' || after[0] == ']' || after[0] == '[') {
			useArray = true
		}
	}
	if useArray {
		arrEnd := strings.LastIndexByte(cleaned, ']')
		if arrEnd > arrStart {
			return cleaned[arrStart : arrEnd+1]
		}
	}
	if objStart >= 0 {
		objEnd := strings.LastIndexByte(cleaned, '}')
		if objEnd > objStart {
			return cleaned[objStart : objEnd+1]
		}
	}
	return cleaned
}

func parseFlexibleTagArray(raw json.RawMessage, defaultGroup, defaultReason string) ([]llmRawTag, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	var out []llmRawTag
	switch trimmed[0] {
	case '[':
		var elems []json.RawMessage
		if err := json.Unmarshal(trimmed, &elems); err != nil {
			return nil, err
		}
		for _, el := range elems {
			elTrim := bytes.TrimSpace(el)
			if len(elTrim) == 0 || bytes.Equal(elTrim, []byte("null")) {
				continue
			}
			switch elTrim[0] {
			case '"':
				var s string
				if err := json.Unmarshal(elTrim, &s); err != nil {
					return nil, err
				}
				if strings.TrimSpace(s) != "" {
					out = append(out, llmRawTag{
						Group:  defaultGroup,
						Tag:    s,
						Reason: defaultReason,
					})
				}
			case '{':
				var item llmRawTag
				if err := json.Unmarshal(elTrim, &item); err != nil {
					return nil, err
				}
				if strings.TrimSpace(item.Group) == "" && strings.TrimSpace(item.GroupName) == "" {
					item.Group = defaultGroup
				}
				if strings.TrimSpace(item.Reason) == "" {
					item.Reason = defaultReason
				}
				out = append(out, item)
			}
		}
	case '{':
		var item llmRawTag
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return nil, err
		}
		if strings.TrimSpace(item.Group) == "" && strings.TrimSpace(item.GroupName) == "" {
			item.Group = defaultGroup
		}
		if strings.TrimSpace(item.Reason) == "" {
			item.Reason = defaultReason
		}
		out = append(out, item)
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, err
		}
		if strings.TrimSpace(s) != "" {
			out = append(out, llmRawTag{
				Group:  defaultGroup,
				Tag:    s,
				Reason: defaultReason,
			})
		}
	}
	return out, nil
}

func appendGroupRawTags(out *[]llmRawTag, groupName string, raw json.RawMessage) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}

	switch trimmed[0] {
	case '{':
		var wrapper struct {
			Group      string          `json:"group"`
			GroupName  string          `json:"group_name"`
			Tag        string          `json:"tag"`
			TagName    string          `json:"tag_name"`
			Confidence flexFloat       `json:"confidence"`
			Reason     string          `json:"reason"`
			Tags       json.RawMessage `json:"tags"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err != nil {
			return err
		}
		effGroup := strings.TrimSpace(wrapper.Group)
		if effGroup == "" {
			effGroup = strings.TrimSpace(wrapper.GroupName)
		}
		if effGroup == "" {
			effGroup = groupName
		}
		if len(bytes.TrimSpace(wrapper.Tags)) > 0 {
			items, err := parseFlexibleTagArray(wrapper.Tags, effGroup, strings.TrimSpace(wrapper.Reason))
			if err != nil {
				return err
			}
			*out = append(*out, items...)
			return nil
		}
		if strings.TrimSpace(wrapper.Tag) != "" || strings.TrimSpace(wrapper.TagName) != "" {
			*out = append(*out, llmRawTag{
				Group:      effGroup,
				Tag:        wrapper.Tag,
				TagName:    wrapper.TagName,
				Confidence: wrapper.Confidence,
				Reason:     wrapper.Reason,
			})
		}
		return nil
	case '[', '"':
		items, err := parseFlexibleTagArray(trimmed, groupName, "")
		if err != nil {
			return err
		}
		*out = append(*out, items...)
		return nil
	default:
		return nil
	}
}

func appendGroupMapRawTags(out *[]llmRawTag, gmap map[string]json.RawMessage, profile ProfileSpec) error {
	handled := make(map[string]bool, len(gmap))
	for _, g := range profile.Groups {
		for k, v := range gmap {
			if strings.EqualFold(strings.TrimSpace(k), strings.TrimSpace(g.Name)) {
				if err := appendGroupRawTags(out, g.Name, v); err != nil {
					return err
				}
				handled[k] = true
			}
		}
	}
	var extraKeys []string
	for k := range gmap {
		if !handled[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	for _, k := range extraKeys {
		if err := appendGroupRawTags(out, k, gmap[k]); err != nil {
			return err
		}
	}
	return nil
}

func parseLLMClassificationOutput(rawContent string, profile ProfileSpec, confidencePct int) ([]TagAssignment, error) {
	out, err := parseLLMClassificationWithExtras(rawContent, EngineOptions{
		Profile:    profile,
		Confidence: confidencePct,
	})
	if err != nil {
		return nil, err
	}
	return out.Tags, nil
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			return true
		}
	}
	return false
}

// TruncateByCharOrWordLimit caps CJK-rich strings by character count and space-delimited languages by word count.
func TruncateByCharOrWordLimit(raw string, limit int) string {
	s := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if s == "" || limit <= 0 {
		return s
	}
	if containsCJK(s) {
		runes := []rune(s)
		if len(runes) <= limit {
			return s
		}
		return strings.TrimSpace(string(runes[:limit]))
	}
	words := strings.Fields(s)
	if len(words) <= limit {
		return s
	}
	return strings.Join(words[:limit], " ")
}

func decodeOptionalStringField(m map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func parseLLMClassificationWithExtras(rawContent string, opts EngineOptions) (ClassificationOutput, error) {
	profile := opts.Profile
	confidencePct := opts.Confidence
	cleaned := extractJSONPayload(rawContent)

	var rawTags []llmRawTag
	var topMap map[string]json.RawMessage
	if strings.HasPrefix(cleaned, "[") {
		items, err := parseFlexibleTagArray([]byte(cleaned), "", "")
		if err != nil {
			return ClassificationOutput{}, fmt.Errorf("failed parsing LLM JSON array: %w", err)
		}
		rawTags = items
	} else {
		if err := json.Unmarshal([]byte(cleaned), &topMap); err != nil {
			return ClassificationOutput{}, fmt.Errorf("failed parsing LLM JSON: %w", err)
		}
		if groupsRaw, ok := topMap["groups"]; ok && len(bytes.TrimSpace(groupsRaw)) > 0 && bytes.TrimSpace(groupsRaw)[0] == '{' {
			var gmap map[string]json.RawMessage
			if err := json.Unmarshal(groupsRaw, &gmap); err != nil {
				return ClassificationOutput{}, fmt.Errorf("failed parsing LLM groups JSON: %w", err)
			}
			if err := appendGroupMapRawTags(&rawTags, gmap, profile); err != nil {
				return ClassificationOutput{}, fmt.Errorf("failed parsing LLM group entries: %w", err)
			}
		} else if tagsRaw, ok := topMap["tags"]; ok && len(bytes.TrimSpace(tagsRaw)) > 0 && bytes.TrimSpace(tagsRaw)[0] == '[' {
			items, err := parseFlexibleTagArray(tagsRaw, "", "")
			if err != nil {
				return ClassificationOutput{}, fmt.Errorf("failed parsing LLM tags JSON: %w", err)
			}
			rawTags = items
		} else {
			filtered := make(map[string]json.RawMessage, len(topMap))
			for k, v := range topMap {
				switch k {
				case "source_lang", "source_language", "lang", "ai_title", "ai_summary", "translated_title", "translated_summary":
					continue
				default:
					filtered[k] = v
				}
			}
			if err := appendGroupMapRawTags(&rawTags, filtered, profile); err != nil {
				return ClassificationOutput{}, fmt.Errorf("failed parsing LLM group map JSON: %w", err)
			}
		}
	}

	out := ClassificationOutput{}
	if topMap != nil {
		out.SourceLanguage = NormalizeLangCode(decodeOptionalStringField(topMap, "source_lang", "source_language", "lang"))
		out.AITitle = TruncateByCharOrWordLimit(decodeOptionalStringField(topMap, "ai_title"), 25)
		out.AISummary = strings.Join(strings.Fields(decodeOptionalStringField(topMap, "ai_summary")), " ")
		if opts.TranslateEnabled {
			tMax := opts.TranslateTitleMaxLen
			if tMax <= 0 {
				tMax = 25
			}
			sMax := opts.TranslateSummaryMaxLen
			if sMax <= 0 {
				sMax = 120
			}
			out.TranslatedTitle = TruncateByCharOrWordLimit(decodeOptionalStringField(topMap, "translated_title"), tMax)
			out.TranslatedSummary = TruncateByCharOrWordLimit(decodeOptionalStringField(topMap, "translated_summary"), sMax)
		}
	}

	groupLimit := make(map[string]int, len(profile.Groups))
	tagByGroupAndName := make(map[string]TagSpec)
	tagByNameOnly := make(map[string][]struct {
		GroupName string
		Tag       TagSpec
	})

	for _, g := range profile.Groups {
		limit := g.MaxResults
		switch strings.ToLower(strings.TrimSpace(g.SelectionMode)) {
		case "single":
			limit = 1
		case "multi":
			limit = 1000
		default:
			if limit <= 0 {
				limit = 1
			}
		}
		groupLimit[g.Name] = limit
		for _, t := range g.Tags {
			key := strings.ToLower(strings.TrimSpace(g.Name)) + "::" + strings.ToLower(strings.TrimSpace(t.Name))
			tagByGroupAndName[key] = t
			normTag := strings.ToLower(strings.TrimSpace(t.Name))
			tagByNameOnly[normTag] = append(tagByNameOnly[normTag], struct {
				GroupName string
				Tag       TagSpec
			}{GroupName: g.Name, Tag: t})
		}
	}

	resolveGroupAndTag := func(rawGroup, rawTag string) (string, TagSpec, bool) {
		tryResolve := func(grp, tg string) (string, TagSpec, bool) {
			if grp != "" {
				exactKey := strings.ToLower(grp) + "::" + strings.ToLower(tg)
				if ts, ok := tagByGroupAndName[exactKey]; ok {
					for _, g := range profile.Groups {
						if strings.EqualFold(g.Name, grp) {
							return g.Name, ts, true
						}
					}
					return grp, ts, true
				}
			}
			if matches := tagByNameOnly[strings.ToLower(tg)]; len(matches) == 1 {
				return matches[0].GroupName, matches[0].Tag, true
			} else if len(matches) > 1 && grp == "" {
				return matches[0].GroupName, matches[0].Tag, true
			}
			return "", TagSpec{}, false
		}

		if grp, ts, ok := tryResolve(rawGroup, rawTag); ok {
			return grp, ts, true
		}
		// Only split "Group/Tag" if verbatim match failed so tag names with "/" (e.g. "快讯/消息") stay intact.
		if strings.Contains(rawTag, "/") {
			parts := strings.SplitN(rawTag, "/", 2)
			if len(parts) == 2 {
				partGroup := strings.TrimSpace(parts[0])
				partTag := strings.TrimSpace(parts[1])
				if partGroup != "" && partTag != "" && (rawGroup == "" || strings.EqualFold(rawGroup, partGroup)) {
					exactKey := strings.ToLower(partGroup) + "::" + strings.ToLower(partTag)
					if ts, ok := tagByGroupAndName[exactKey]; ok {
						for _, g := range profile.Groups {
							if strings.EqualFold(g.Name, partGroup) {
								return g.Name, ts, true
							}
						}
						return partGroup, ts, true
					}
				}
			}
		}
		return "", TagSpec{}, false
	}

	threshold := float64(confidencePct) / 100.0
	if confidencePct <= 0 {
		threshold = 0.6
	}

	type candidateAssignment struct {
		Assignment TagAssignment
		Priority   int
	}

	var candidates []candidateAssignment
	seenTagID := make(map[uint]bool)
	seenKey := make(map[string]bool)
	belowThresholdCount := 0
	unmatchedCount := 0
	bestFilteredTag := ""
	bestFilteredConf := -1.0

	for _, item := range rawTags {
		rawGroup := strings.TrimSpace(item.Group)
		if rawGroup == "" {
			rawGroup = strings.TrimSpace(item.GroupName)
		}
		rawTag := strings.TrimSpace(item.Tag)
		if rawTag == "" {
			rawTag = strings.TrimSpace(item.TagName)
		}
		if rawTag == "" {
			continue
		}

		var conf float64
		if !item.Confidence.Set {
			conf = 0.85
		} else {
			conf = item.Confidence.Value
			if conf < 0 {
				conf = 0
			} else if conf > 1.0 && conf <= 100.0 {
				conf = conf / 100.0
			} else if conf > 100.0 {
				conf = 1.0
			}
		}

		resolvedGroup, resolvedTag, found := resolveGroupAndTag(rawGroup, rawTag)
		if !found {
			unmatchedCount++
			continue
		}

		if conf < threshold {
			belowThresholdCount++
			if conf > bestFilteredConf {
				bestFilteredConf = conf
				bestFilteredTag = resolvedGroup + "/" + resolvedTag.Name
			}
			continue
		}

		dedupeKey := resolvedGroup + "::" + resolvedTag.Name
		if (resolvedTag.ID > 0 && seenTagID[resolvedTag.ID]) || seenKey[dedupeKey] {
			continue
		}
		if resolvedTag.ID > 0 {
			seenTagID[resolvedTag.ID] = true
		}
		seenKey[dedupeKey] = true

		candidates = append(candidates, candidateAssignment{
			Assignment: TagAssignment{
				TagID:      resolvedTag.ID,
				GroupName:  resolvedGroup,
				TagName:    resolvedTag.Name,
				Confidence: math.Round(conf*10000) / 10000,
				Provider:   "llm",
				Reason:     strings.TrimSpace(item.Reason),
			},
			Priority: resolvedTag.Priority,
		})
	}

	const prioritySortWeight = 0.005
	sort.SliceStable(candidates, func(i, j int) bool {
		scoreI := candidates[i].Assignment.Confidence + float64(candidates[i].Priority)*prioritySortWeight
		scoreJ := candidates[j].Assignment.Confidence + float64(candidates[j].Priority)*prioritySortWeight
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		return candidates[i].Assignment.Confidence > candidates[j].Assignment.Confidence
	})

	groupCounts := make(map[string]int)
	var final []TagAssignment
	for _, c := range candidates {
		gName := c.Assignment.GroupName
		limit := groupLimit[gName]
		if limit <= 0 {
			limit = 1
		}
		if groupCounts[gName] >= limit {
			continue
		}
		groupCounts[gName]++
		final = append(final, c.Assignment)
	}

	if len(final) == 0 {
		switch {
		case belowThresholdCount > 0:
			return ClassificationOutput{}, fmt.Errorf("no tags met confidence threshold %.2f (%d candidate(s) below threshold, highest: %s %.2f)", threshold, belowThresholdCount, bestFilteredTag, bestFilteredConf)
		case unmatchedCount > 0:
			return ClassificationOutput{}, fmt.Errorf("LLM returned %d tag(s), none matched configured taxonomy", unmatchedCount)
		default:
			return ClassificationOutput{}, errors.New("LLM returned 0 classification tags")
		}
	}
	out.Tags = final
	return out, nil
}

func (l *LLMClassifier) ListOllamaModels(ctx context.Context, baseURL string) ([]OllamaModelInfo, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	endpoint := strings.TrimSuffix(baseURL, "/api/chat")
	endpoint = strings.TrimSuffix(endpoint, "/v1")
	endpoint += "/api/tags"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		Models []struct {
			Name       string `json:"name"`
			Size       int64  `json:"size"`
			ModifiedAt string `json:"modified_at"`
			Details    struct {
				Family            string `json:"family"`
				ParameterSize     string `json:"parameter_size"`
				QuantizationLevel string `json:"quantization_level"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	out := make([]OllamaModelInfo, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		out = append(out, OllamaModelInfo{
			Name:       m.Name,
			Size:       m.Size,
			ModifiedAt: m.ModifiedAt,
			Family:     m.Details.Family,
			ParamSize:  m.Details.ParameterSize,
			QuantLevel: m.Details.QuantizationLevel,
		})
	}
	return out, nil
}

func (l *LLMClassifier) PullOllamaModel(ctx context.Context, baseURL, modelName string, onProgress func(ProgressUpdate)) error {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return errors.New("model name is required")
	}
	endpoint := strings.TrimSuffix(baseURL, "/api/chat")
	endpoint = strings.TrimSuffix(endpoint, "/v1")
	endpoint += "/api/pull"

	pullCtx, cancel := context.WithTimeout(ctx, 60*time.Minute)
	defer cancel()

	if onProgress != nil {
		onProgress(ProgressUpdate{
			Stage:         "resolving",
			Message:       "pulling manifest",
			CurrentItem:   modelName,
			Percent:       -1,
			Indeterminate: true,
		})
	}

	pullClient := &http.Client{Timeout: 0}
	body, _ := json.Marshal(map[string]any{
		"name":   modelName,
		"stream": true,
	})
	req, err := http.NewRequestWithContext(pullCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := pullClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	type layerState struct {
		total     int64
		completed int64
	}
	layers := make(map[string]layerState)
	lastStage := ""
	lastEmit := time.Time{}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var chunk struct {
			Status    string `json:"status"`
			Digest    string `json:"digest"`
			Total     int64  `json:"total"`
			Completed int64  `json:"completed"`
			Error     string `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			continue
		}
		if strings.TrimSpace(chunk.Error) != "" {
			return errors.New(strings.TrimSpace(chunk.Error))
		}

		if chunk.Digest != "" && chunk.Total > 0 {
			comp := chunk.Completed
			if comp < 0 {
				comp = 0
			}
			if comp > chunk.Total {
				comp = chunk.Total
			}
			prev := layers[chunk.Digest]
			if chunk.Total > prev.total {
				prev.total = chunk.Total
			}
			if comp > prev.completed {
				prev.completed = comp
			}
			layers[chunk.Digest] = prev
		}

		var sumTotal, sumCompleted int64
		for _, ls := range layers {
			sumTotal += ls.total
			sumCompleted += ls.completed
		}

		lowerStatus := strings.ToLower(strings.TrimSpace(chunk.Status))
		stage := "downloading"
		pct := float64(-1)
		indeterminate := sumTotal <= 0

		switch {
		case lowerStatus == "success":
			stage = "ready"
			pct = 100
			indeterminate = false
		case strings.Contains(lowerStatus, "verifying"):
			stage = "verifying"
			if sumTotal > 0 {
				pct = 99
				indeterminate = false
			} else {
				indeterminate = true
			}
		case strings.Contains(lowerStatus, "writing manifest") || strings.Contains(lowerStatus, "removing"):
			stage = "finalizing"
			if sumTotal > 0 {
				pct = 99.5
				indeterminate = false
			} else {
				indeterminate = true
			}
		case strings.Contains(lowerStatus, "manifest") || (sumTotal <= 0 && !strings.HasPrefix(lowerStatus, "pulling ")):
			stage = "resolving"
			indeterminate = true
		default:
			stage = "downloading"
			if sumTotal > 0 {
				pct = (float64(sumCompleted) / float64(sumTotal)) * 99.0
				if pct > 99.0 {
					pct = 99.0
				}
				indeterminate = false
			}
		}

		currentItem := strings.TrimSpace(chunk.Digest)
		if currentItem != "" {
			short := strings.TrimPrefix(currentItem, "sha256:")
			if len(short) > 12 {
				short = short[:12]
			}
			currentItem = short
		} else {
			currentItem = modelName
		}

		now := time.Now()
		if onProgress != nil && (stage != lastStage || stage == "ready" || now.Sub(lastEmit) >= 120*time.Millisecond) {
			lastStage = stage
			lastEmit = now
			onProgress(ProgressUpdate{
				Stage:          stage,
				Message:        strings.TrimSpace(chunk.Status),
				CurrentItem:    currentItem,
				CompletedBytes: sumCompleted,
				TotalBytes:     sumTotal,
				Percent:        pct,
				Indeterminate:  indeterminate,
			})
		}
	}
	if err := scanner.Err(); err != nil {
		if pullCtx.Err() != nil {
			return pullCtx.Err()
		}
		return err
	}
	if pullCtx.Err() != nil {
		return pullCtx.Err()
	}
	return nil
}

func isTextInTargetLanguage(text, target string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	var hanCount, kanaCount, hangulCount, latinCount int
	for _, r := range trimmed {
		switch {
		case unicode.Is(unicode.Han, r):
			hanCount++
		case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			kanaCount++
		case unicode.Is(unicode.Hangul, r):
			hangulCount++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			latinCount++
		}
	}
	norm := strings.ToLower(strings.TrimSpace(target))
	switch {
	case strings.HasPrefix(norm, "zh"), norm == "":
		if kanaCount > 0 || hangulCount > 0 {
			return false
		}
		return hanCount >= 2 && hanCount*3 >= (hanCount+latinCount)
	case strings.HasPrefix(norm, "ja"):
		return kanaCount >= 1
	case strings.HasPrefix(norm, "ko"):
		return hangulCount >= 1
	case strings.HasPrefix(norm, "en"):
		return latinCount >= 3 && hanCount == 0 && kanaCount == 0 && hangulCount == 0
	default:
		return true
	}
}

func (l *LLMClassifier) translateTitleAndSummary(
	ctx context.Context,
	protocol, baseURL, apiKey, modelName string,
	aiTitle, aiSummary, targetCode string,
	titleMax, summaryMax int,
) (string, string, error) {
	targetLabel := translateLanguageLabel(targetCode)
	sysPrompt := fmt.Sprintf(
		`Translate the given headline and summary into %s. Return ONLY valid JSON: {"translated_title":"<headline in %s, <=%d chars/words>","translated_summary":"<summary in %s, <=%d chars/words>"}. Never keep source language if it differs from %s.`,
		targetLabel, targetLabel, titleMax, targetLabel, summaryMax, targetLabel,
	)
	userPrompt := fmt.Sprintf("Headline: %s\nSummary: %s", strings.TrimSpace(aiTitle), strings.TrimSpace(aiSummary))
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"translated_title":   map[string]any{"type": "string"},
			"translated_summary": map[string]any{"type": "string"},
		},
		"required":             []string{"translated_title", "translated_summary"},
		"additionalProperties": false,
	}

	raw, err := l.callLLMChat(ctx, protocol, baseURL, apiKey, modelName, sysPrompt, userPrompt, schema)
	if err != nil {
		return "", "", err
	}

	jsonText := extractJSONPayload(raw)
	if jsonText == "" {
		return "", "", errors.New("translation fallback returned non-JSON")
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal([]byte(jsonText), &parsed); err != nil {
		return "", "", err
	}
	trTitle := decodeOptionalStringField(parsed, "translated_title")
	trSummary := decodeOptionalStringField(parsed, "translated_summary")
	return trTitle, trSummary, nil
}

func (l *LLMClassifier) callLLMChat(ctx context.Context, protocol, baseURL, apiKey, modelName, systemPrompt, userPrompt string, schema map[string]any) (string, error) {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "ollama", "":
		return l.callOllamaChat(ctx, baseURL, modelName, systemPrompt, userPrompt, schema)
	case "openai":
		return l.callOpenAIChat(ctx, baseURL, apiKey, modelName, systemPrompt, userPrompt)
	case "gemini":
		return l.callGeminiChat(ctx, baseURL, apiKey, modelName, systemPrompt, userPrompt)
	case "claude":
		return l.callClaudeChat(ctx, baseURL, apiKey, modelName, systemPrompt, userPrompt)
	default:
		return "", fmt.Errorf("unsupported LLM protocol: %s", protocol)
	}
}

func (l *LLMClassifier) callGeminiChat(ctx context.Context, baseURL, apiKey, modelName, systemPrompt, userPrompt string) (string, error) {
	root := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if root == "" {
		root = DefaultProtocolBaseURL("gemini")
	}
	cleanModel := strings.TrimPrefix(strings.TrimSpace(modelName), "models/")
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", root, url.PathEscape(cleanModel))
	if key := strings.TrimSpace(apiKey); key != "" {
		endpoint += "?key=" + url.QueryEscape(key)
	}

	buildBody := func() ([]byte, error) {
		payload := map[string]any{
			"systemInstruction": map[string]any{
				"parts": []map[string]string{{"text": systemPrompt}},
			},
			"contents": []map[string]any{
				{
					"role":  "user",
					"parts": []map[string]string{{"text": userPrompt}},
				},
			},
			"generationConfig": map[string]any{
				"temperature":      0.0,
				"responseMimeType": "application/json",
			},
		}
		return json.Marshal(payload)
	}

	respBytes, _, err := l.postJSONPayload(ctx, endpoint, "", buildBody)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("invalid gemini response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("gemini error: %s", parsed.Error.Message)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response from gemini")
	}
	var sb strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	return sb.String(), nil
}

func (l *LLMClassifier) callClaudeChat(ctx context.Context, baseURL, apiKey, modelName, systemPrompt, userPrompt string) (string, error) {
	root := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if root == "" {
		root = DefaultProtocolBaseURL("claude")
	}
	endpoint := root
	switch {
	case strings.HasSuffix(endpoint, "/messages"):
	case strings.HasSuffix(endpoint, "/v1"):
		endpoint += "/messages"
	default:
		endpoint += "/v1/messages"
	}

	payload := map[string]any{
		"model":       strings.TrimSpace(modelName),
		"max_tokens":  2048,
		"temperature": 0.0,
		"system":      systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	if key := strings.TrimSpace(apiKey); key != "" {
		req.Header.Set("x-api-key", key)
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("invalid claude response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("claude error: %s", parsed.Error.Message)
	}
	var sb strings.Builder
	for _, block := range parsed.Content {
		if block.Text != "" {
			sb.WriteString(block.Text)
		}
	}
	if sb.Len() == 0 {
		return "", errors.New("empty response from claude")
	}
	return sb.String(), nil
}

// ProbeLLMEndpoint performs a zero-token GET request to verify endpoint reachability
// and authentication, returning any discovered models.
func (l *LLMClassifier) ProbeLLMEndpoint(ctx context.Context, protocol, baseURL, apiKey string) ([]LLMModelCandidate, error) {
	proto := strings.ToLower(strings.TrimSpace(protocol))
	if proto == "" {
		proto = "ollama"
	}
	root := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if root == "" {
		root = DefaultProtocolBaseURL(proto)
	}
	if root == "" {
		return nil, errors.New("endpoint URL is required")
	}

	probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var endpoint string
	switch proto {
	case "ollama":
		endpoint = root + "/api/tags"
	case "openai":
		switch {
		case strings.HasSuffix(root, "/models"):
			endpoint = root
		case strings.HasSuffix(root, "/v1"):
			endpoint = root + "/models"
		default:
			endpoint = root + "/v1/models"
		}
	case "gemini":
		endpoint = root + "/v1beta/models"
		if key := strings.TrimSpace(apiKey); key != "" {
			endpoint += "?key=" + url.QueryEscape(key)
		}
	case "claude":
		if strings.HasSuffix(root, "/v1") {
			endpoint = root + "/models"
		} else {
			endpoint = root + "/v1/models"
		}
	default:
		return nil, fmt.Errorf("unsupported LLM protocol: %s", proto)
	}

	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if key := strings.TrimSpace(apiKey); key != "" {
		switch proto {
		case "openai", "ollama":
			req.Header.Set("Authorization", "Bearer "+key)
		case "claude":
			req.Header.Set("x-api-key", key)
			req.Header.Set("anthropic-version", "2023-06-01")
		}
	} else if proto == "claude" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}

	resp, err := l.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	out := make([]LLMModelCandidate, 0)
	switch proto {
	case "ollama":
		var parsed struct {
			Models []struct {
				Name       string `json:"name"`
				Size       int64  `json:"size"`
				ModifiedAt string `json:"modified_at"`
			} `json:"models"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, fmt.Errorf("invalid ollama tags response: %w", err)
		}
		for _, m := range parsed.Models {
			if strings.TrimSpace(m.Name) != "" {
				out = append(out, LLMModelCandidate{ID: m.Name, Name: m.Name, Size: m.Size, ModifiedAt: m.ModifiedAt})
			}
		}
	case "openai", "claude":
		var parsed struct {
			Data []struct {
				ID          string `json:"id"`
				DisplayName string `json:"display_name"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &parsed); err == nil {
			for _, m := range parsed.Data {
				if strings.TrimSpace(m.ID) == "" {
					continue
				}
				name := strings.TrimSpace(m.DisplayName)
				if name == "" {
					name = m.ID
				}
				out = append(out, LLMModelCandidate{ID: m.ID, Name: name})
			}
		}
	case "gemini":
		var parsed struct {
			Models []struct {
				Name        string `json:"name"`
				DisplayName string `json:"displayName"`
			} `json:"models"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, fmt.Errorf("invalid gemini models response: %w", err)
		}
		for _, m := range parsed.Models {
			id := strings.TrimPrefix(strings.TrimSpace(m.Name), "models/")
			if id == "" {
				continue
			}
			name := strings.TrimSpace(m.DisplayName)
			if name == "" {
				name = id
			}
			out = append(out, LLMModelCandidate{ID: id, Name: name})
		}
	}
	return out, nil
}

// NormalizeLangCode canonicalizes common BCP-47/locale codes (e.g. zh_CN -> zh-CN).
func NormalizeLangCode(code string) string {
	norm := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "_", "-"))
	switch {
	case norm == "":
		return ""
	case norm == "zh" || norm == "zh-cn" || norm == "zh-hans" || norm == "zh-sg" || norm == "chinese":
		return "zh-CN"
	case norm == "zh-tw" || norm == "zh-hk" || norm == "zh-hant":
		return "zh-TW"
	case strings.HasPrefix(norm, "en"):
		return "en"
	case strings.HasPrefix(norm, "ja") || norm == "japanese":
		return "ja"
	case strings.HasPrefix(norm, "ko") || norm == "korean":
		return "ko"
	default:
		return norm
	}
}

// IsSameLanguage returns true when sourceLang and targetLang denote the same display language.
func IsSameLanguage(sourceLang, targetLang string) bool {
	s := NormalizeLangCode(sourceLang)
	t := NormalizeLangCode(targetLang)
	if s == "" || t == "" {
		return false
	}
	if s == t {
		return true
	}
	return false
}

// DetectTextLanguage provides deterministic script-based language detection as a safeguard
// when small models misreport source_lang.
func DetectTextLanguage(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	var hanCount, kanaCount, hangulCount, latinCount int
	for _, r := range trimmed {
		switch {
		case unicode.Is(unicode.Han, r):
			hanCount++
		case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			kanaCount++
		case unicode.Is(unicode.Hangul, r):
			hangulCount++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			latinCount++
		}
	}
	switch {
	case kanaCount >= 2:
		return "ja"
	case hangulCount >= 2:
		return "ko"
	case hanCount >= 3 && hanCount*3 >= (hanCount+latinCount):
		return "zh-CN"
	case latinCount >= 4 && hanCount == 0 && kanaCount == 0 && hangulCount == 0:
		return "en"
	default:
		return ""
	}
}

func resolveSourceLanguage(llmLang, sampleText string) string {
	detected := DetectTextLanguage(sampleText)
	normLLM := NormalizeLangCode(llmLang)
	if detected != "" {
		// Preserve zh-TW distinction if script says zh-CN and LLM explicitly said zh-TW
		if detected == "zh-CN" && normLLM == "zh-TW" {
			return "zh-TW"
		}
		return detected
	}
	return normLLM
}
