package classification

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClassificationProfile() ProfileSpec {
	return ProfileSpec{
		ID:   1,
		Name: "Default",
		Groups: []GroupSpec{
			{
				ID:            10,
				Name:          "Topic",
				SelectionMode: "single",
				MaxResults:    1,
				Tags: []TagSpec{
					{
						ID:          101,
						Name:        "Tech",
						Description: "Computing, AI and software engineering",
						Keywords:    []string{"chip", "GPU"},
					},
					{
						ID:          102,
						Name:        "Finance",
						Description: "Economy, central banks and markets",
						Keywords:    []string{"GDP", "Fed"},
					},
				},
			},
		},
	}
}

func testRichNewsProfile() ProfileSpec {
	return ProfileSpec{
		ID:   2,
		Name: "News",
		Groups: []GroupSpec{
			{
				ID:            1,
				Name:          "体裁",
				SelectionMode: "single",
				MaxResults:    1,
				Tags: []TagSpec{
					{ID: 11, Name: "快讯/消息", Priority: 10, Keywords: []string{"据悉", "消息"}},
					{ID: 12, Name: "深度/特稿", Priority: 9, Keywords: []string{"调查", "专访"}},
				},
			},
			{
				ID:            2,
				Name:          "领域",
				SelectionMode: "limit",
				MaxResults:    2,
				Tags: []TagSpec{
					{ID: 21, Name: "国际政治", Priority: 11, Keywords: []string{"外交", "领事"}},
					{ID: 22, Name: "Hard/Tech", Priority: 0, Keywords: []string{"chip"}},
				},
			},
			{
				ID:            3,
				Name:          "区域",
				SelectionMode: "limit",
				MaxResults:    2,
				Tags: []TagSpec{
					{ID: 31, Name: "中国", Priority: 10, Keywords: []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "北京", "上海"}},
					{ID: 32, Name: "亚太", Priority: 9, Keywords: []string{"日本", "东京", "大阪", "韩国", "首尔", "印度", "东盟", "澳大利亚", "新加坡", "半岛"}},
				},
			},
		},
	}
}

func TestBuildLLMPromptsCompactAndThreeTierKeywords(t *testing.T) {
	rich := testRichNewsProfile()
	sys, usr := buildLLMPrompts("Quantum Processor Breakthrough", "TechNews", "Researchers built a fault-tolerant quantum circuit.", rich, "")
	if !strings.Contains(sys, "Level-2") || !strings.Contains(sys, "Level-3") || !strings.Contains(sys, "NEVER invent unlisted keywords") {
		t.Fatalf("expected strict preset 3-tier classification guidance in prompt: %s", sys)
	}
	if !strings.Contains(sys, "^10") || !strings.Contains(sys, "^9") {
		t.Fatalf("expected compact ^priority markers in prompt: %s", sys)
	}
	if strings.Contains(sys, "^0") {
		t.Fatalf("did not expect ^0 clutter in prompt: %s", sys)
	}
	if strings.Contains(sys, "[optional_keywords:") || strings.Contains(sys, "[priority:") {
		t.Fatalf("expected token-saving compact notation instead of verbose brackets: %s", sys)
	}
	if !strings.Contains(sys, "日本") || !strings.Contains(sys, "k1") || !strings.Contains(sys, "半岛") {
		t.Fatalf("expected full preset Level-3 list inside compact [...] brackets: %s", sys)
	}
	if !strings.Contains(sys, `"groups"`) || !strings.Contains(sys, `<exact tag name from group 区域>`) || !strings.Contains(sys, `"keywords"`) {
		t.Fatalf("expected groups example structure with keywords array in prompt: %s", sys)
	}
	if !strings.Contains(usr, "Quantum Processor Breakthrough") {
		t.Fatalf("expected title in user prompt: %s", usr)
	}

	// Verify Level-3 outputs strictly reject unlisted/hallucinated keywords while allowing unlimited valid presets.
	raw := `{"groups":{"体裁":{"reason":"news","tags":[{"tag":"快讯/消息","confidence":0.9,"keywords":["消息"]}]},"领域":{"reason":"tech","tags":[{"tag":"Hard/Tech","confidence":0.88,"keywords":["chip","InventedEntity"]}]},"区域":{"reason":"asia","tags":[{"tag":"亚太","confidence":0.95,"keywords":["日本","东京","Faraday Future","大阪","韩国","东盟"]}]}}}`
	tags, err := parseLLMClassificationOutput(raw, rich, 60)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	enriched := enrichAssignedKeywordsFromText(tags, rich, "半岛新动态", "首尔与日本东京联合声明")
	foundAP := false
	for _, tg := range enriched {
		if tg.GroupName == "区域" && tg.TagName == "亚太" {
			foundAP = true
			kwJoined := strings.Join(tg.Keywords, ",")
			if strings.Contains(kwJoined, "Faraday Future") {
				t.Fatalf("expected unlisted hallucinated keyword Faraday Future to be dropped, got %v", tg.Keywords)
			}
			for _, want := range []string{"日本", "东京", "大阪", "韩国", "东盟", "首尔", "半岛"} {
				if !strings.Contains(kwJoined, want) {
					t.Fatalf("expected preset Level-3 keyword %q in %v", want, tg.Keywords)
				}
			}
		}
	}
	if !foundAP {
		t.Fatalf("expected 亚太 Level-2 tag in enriched output: %+v", enriched)
	}
}

func TestDefaultTemplatesLoadFromI18nFiles(t *testing.T) {
	zh := DefaultTemplate("zh_CN")
	if zh.Name != "默认新闻分类" || len(zh.Groups) != 3 {
		t.Fatalf("expected zh_CN default taxonomy from i18n file, got name=%q groups=%d", zh.Name, len(zh.Groups))
	}
	en := DefaultTemplate("en_US")
	if en.Name != "Default News Taxonomy" || len(en.Groups) != 3 {
		t.Fatalf("expected en_US default taxonomy from i18n file, got name=%q groups=%d", en.Name, len(en.Groups))
	}
	// Ensure Mainland China and Japan sit cleanly as Level-3 presets under Region -> 亚太 / Asia-Pacific
	regionZh := zh.Groups[2]
	var apKeywords []string
	for _, tg := range regionZh.Tags {
		if tg.Name == "亚太" {
			apKeywords = tg.Keywords
		}
		if tg.Name == "中国大陆" || tg.Name == "东亚" {
			t.Fatalf("unexpected overlapping Level-2 tag %q in redesigned region hierarchy", tg.Name)
		}
	}
	joined := strings.Join(apKeywords, ",")
	if !strings.Contains(joined, "中国大陆") || !strings.Contains(joined, "日本") {
		t.Fatalf("expected 中国大陆 and 日本 as Level-3 tags under 亚太, got %v", apKeywords)
	}
}

func TestBuildOllamaTaxonomySchema(t *testing.T) {
	rich := testRichNewsProfile()
	schema := buildOllamaTaxonomySchema(rich)
	if schema == nil {
		t.Fatal("expected non-nil schema")
	}
	props := schema["properties"].(map[string]any)
	groupsObj := props["groups"].(map[string]any)
	groupProps := groupsObj["properties"].(map[string]any)

	genreTags := groupProps["体裁"].(map[string]any)["properties"].(map[string]any)["tags"].(map[string]any)
	if genreTags["maxItems"] != 1 {
		t.Fatalf("expected single group maxItems=1, got %v", genreTags["maxItems"])
	}
	regionTags := groupProps["区域"].(map[string]any)["properties"].(map[string]any)["tags"].(map[string]any)
	if regionTags["maxItems"] != 2 {
		t.Fatalf("expected limit group maxItems=2, got %v", regionTags["maxItems"])
	}
	regionItemProps := regionTags["items"].(map[string]any)["properties"].(map[string]any)
	enumList := regionItemProps["tag"].(map[string]any)["enum"].([]string)
	if len(enumList) != 2 || enumList[0] != "中国" || enumList[1] != "亚太" {
		t.Fatalf("unexpected region enum list: %v", enumList)
	}

	emptySchema := buildOllamaTaxonomySchema(ProfileSpec{Groups: []GroupSpec{{Name: "Empty"}}})
	if emptySchema != nil {
		t.Fatalf("expected nil schema when no groups have tags, got %v", emptySchema)
	}
}

func TestParseLLMClassificationOutputDiagnosticsAndFormats(t *testing.T) {
	profile := testClassificationProfile()

	t.Run("accepts bare array and percentage confidence", func(t *testing.T) {
		raw := `[{"group":"Topic","tag":"Tech","confidence":"85%","reason":"Quantum hardware advance"}]`
		tags, err := parseLLMClassificationOutput(raw, profile, 60)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 1 || tags[0].TagName != "Tech" || tags[0].Confidence != 0.85 {
			t.Fatalf("unexpected parsed tags: %+v", tags)
		}
	})

	t.Run("parses group-level reason-first schema and preserves slashes in tag names", func(t *testing.T) {
		rich := testRichNewsProfile()
		raw := `[Result] {"groups":{"体裁":{"reason":"突发外交消息报道","tags":[{"tag":"快讯/消息","confidence":0.95}]},"领域":{"reason":"涉及中日外交会谈","tags":[{"tag":"国际政治","confidence":0.96}]},"区域":{"reason":"涉及日本首相与中方在北京会谈","tags":[{"tag":"亚太","confidence":0.92},{"tag":"中国","confidence":0.90},{"tag":"亚太","confidence":0.85}]}}}`
		tags, err := parseLLMClassificationOutput(raw, rich, 60)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 4 {
			t.Fatalf("expected 4 deduped tags across 3 groups, got %d: %+v", len(tags), tags)
		}
		foundSlashTag := false
		foundAP := false
		foundCN := false
		for _, tg := range tags {
			if tg.GroupName == "体裁" && tg.TagName == "快讯/消息" && tg.Reason == "突发外交消息报道" {
				foundSlashTag = true
			}
			if tg.GroupName == "区域" && tg.TagName == "亚太" && tg.Reason == "涉及日本首相与中方在北京会谈" {
				foundAP = true
			}
			if tg.GroupName == "区域" && tg.TagName == "中国" {
				foundCN = true
			}
		}
		if !foundSlashTag || !foundAP || !foundCN {
			t.Fatalf("expected slash tag and both bilateral region tags inheriting group reason, got %+v", tags)
		}
	})

	t.Run("parses unwrapped top-level group map with plain string tags", func(t *testing.T) {
		raw := `{"Topic":{"reason":"Discusses AI chips","tags":["Tech"]}}`
		tags, err := parseLLMClassificationOutput(raw, profile, 60)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 1 || tags[0].TagName != "Tech" || tags[0].Confidence != 0.85 || tags[0].Reason != "Discusses AI chips" {
			t.Fatalf("unexpected unwrapped parsed tags: %+v", tags)
		}
	})

	t.Run("still supports legacy Group/Tag shorthand when verbatim match fails", func(t *testing.T) {
		raw := `{"tags":[{"tag":"Topic/Tech","confidence":0.9}]}`
		tags, err := parseLLMClassificationOutput(raw, profile, 60)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 1 || tags[0].GroupName != "Topic" || tags[0].TagName != "Tech" {
			t.Fatalf("expected Topic/Tech shorthand resolution, got %+v", tags)
		}
	})

	t.Run("preserves explicit zero confidence and reports threshold failure", func(t *testing.T) {
		raw := `{"tags":[{"group":"Topic","tag":"Tech","confidence":0,"reason":"uncertain"}]}`
		_, err := parseLLMClassificationOutput(raw, profile, 60)
		if err == nil || !strings.Contains(err.Error(), "confidence threshold") {
			t.Fatalf("expected threshold failure error, got: %v", err)
		}
	})

	t.Run("defaults omitted confidence to 0.85", func(t *testing.T) {
		raw := `{"tags":[{"group":"Topic","tag":"Finance","reason":"central bank policy"}]}`
		tags, err := parseLLMClassificationOutput(raw, profile, 60)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 1 || tags[0].Confidence != 0.85 {
			t.Fatalf("expected 0.85 default confidence, got %+v", tags)
		}
	})

	t.Run("reports zero tags error rather than silent empty success", func(t *testing.T) {
		_, err := parseLLMClassificationOutput(`{"tags":[]}`, profile, 60)
		if err == nil || !strings.Contains(err.Error(), "0 classification tags") {
			t.Fatalf("expected 0 tags error, got %v", err)
		}
	})

	t.Run("reports unmatched taxonomy error", func(t *testing.T) {
		raw := `{"tags":[{"group":"Topic","tag":"UnknownTag","confidence":0.9}]}`
		_, err := parseLLMClassificationOutput(raw, profile, 60)
		if err == nil || !strings.Contains(err.Error(), "none matched configured taxonomy") {
			t.Fatalf("expected unmatched taxonomy error, got %v", err)
		}
	})
}

func TestLLMClassifyItemOllamaSchemaAndFallback(t *testing.T) {
	t.Run("sends structured schema format and think=false on Ollama", func(t *testing.T) {
		var sawSchema bool
		var sawThinkFalse bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, ok := body["format"].(map[string]any); ok {
				sawSchema = true
			}
			if th, ok := body["think"].(bool); ok && !th {
				sawThinkFalse = true
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":{"content":"{\"groups\":{\"Topic\":{\"reason\":\"Monetary tightening affects bond yields\",\"tags\":[{\"tag\":\"Finance\",\"confidence\":0.82}]}}}"}}`))
		}))
		defer srv.Close()

		cls := NewLLMClassifier()
		tags, err := cls.ClassifyItem(context.Background(), InputItem{
			Title:   "Treasury yields rise after policy statement",
			Content: "Fixed-income investors repriced long-duration sovereign debt overnight.",
		}, EngineOptions{
			Provider:    "llm",
			LLMProtocol: "ollama",
			LLMURL:      srv.URL,
			LLMModel:    "qwen3.5:2b",
			Confidence:  60,
			Profile:     testClassificationProfile(),
		})
		if err != nil {
			t.Fatalf("ClassifyItem failed: %v", err)
		}
		if !sawSchema || !sawThinkFalse {
			t.Fatalf("expected schema format and think=false, got schema=%v think=%v", sawSchema, sawThinkFalse)
		}
		if len(tags) != 1 || tags[0].TagName != "Finance" || tags[0].Reason == "" {
			t.Fatalf("expected semantic Finance tag with group reason, got %+v", tags)
		}
	})

	t.Run("falls back on HTTP 400 to json format without think", func(t *testing.T) {
		attempts := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts++
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			_, hasThink := body["think"]
			_, isSchema := body["format"].(map[string]any)
			if hasThink || isSchema {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"unsupported format schema or think field"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":{"content":"{\"Topic\":{\"reason\":\"Software engineering topic\",\"tags\":[\"Tech\"]}}"}}`))
		}))
		defer srv.Close()

		cls := NewLLMClassifier()
		tags, err := cls.ClassifyItem(context.Background(), InputItem{
			Title:   "Compiler Optimization Released",
			Content: "A new LLVM backend pass reduces memory pressure.",
		}, EngineOptions{
			Provider:    "llm",
			LLMProtocol: "ollama",
			LLMURL:      srv.URL,
			LLMModel:    "legacy-model",
			Confidence:  60,
			Profile:     testClassificationProfile(),
		})
		if err != nil {
			t.Fatalf("expected HTTP 400 fallback to succeed, got error: %v", err)
		}
		if attempts != 4 {
			t.Fatalf("expected 4 progressive attempts ending in plain json without think, got %d", attempts)
		}
		if len(tags) != 1 || tags[0].TagName != "Tech" || tags[0].Confidence != 0.85 {
			t.Fatalf("unexpected fallback tags: %+v", tags)
		}
	})
}

func TestParseLLMClassificationOutput_PriorityOrderingAndThreshold(t *testing.T) {
	profile := ProfileSpec{
		ID:   3,
		Name: "RegionPriority",
		Groups: []GroupSpec{
			{
				ID:            1,
				Name:          "区域",
				SelectionMode: "limit",
				MaxResults:    2,
				Tags: []TagSpec{
					{ID: 101, Name: "亚太", Priority: 6},
					{ID: 102, Name: "中国", Priority: 12},
					{ID: 103, Name: "日本", Priority: 12},
					{ID: 104, Name: "全球", Priority: 14},
				},
			},
		},
	}

	// 亚太 has slightly higher raw confidence (0.91) than 中国 (0.90) & 日本 (0.90),
	// but lower priority (6 vs 12): (0.90+0.06=0.96) > (0.91+0.03=0.94).
	// Meanwhile 全球 has highest priority (14) but is below threshold 0.60 so MUST be rejected!
	raw := `{"groups":{"区域":{"reason":"中日外交","tags":[{"tag":"亚太","confidence":0.91},{"tag":"中国","confidence":0.90},{"tag":"日本","confidence":0.90},{"tag":"全球","confidence":0.40}]}}}`
	tags, err := parseLLMClassificationOutput(raw, profile, 60)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 selected tags, got %+v", tags)
	}
	if tags[0].TagName != "中国" || tags[1].TagName != "日本" {
		t.Fatalf("expected higher-priority 中国 and 日本 to outrank 亚太, got %+v", tags)
	}
	if tags[0].Confidence != 0.90 || tags[1].Confidence != 0.90 {
		t.Fatalf("expected uninflated confidence 0.90 preserved, got %+v", tags)
	}
}

func TestLLMClassifyItemRespectsMaxCharsAndStrategy(t *testing.T) {
	var seenUsers []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		for _, m := range body.Messages {
			if m.Role == "user" {
				seenUsers = append(seenUsers, m.Content)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":{"content":"{\"groups\":{\"Topic\":{\"reason\":\"Matches finance\",\"tags\":[{\"tag\":\"Finance\",\"confidence\":0.9}]}}}"}}`))
	}))
	defer srv.Close()

	cls := NewLLMClassifier()
	item := InputItem{
		Title:   "HEAD_TITLE",
		Content: "HEAD_BODY_" + strings.Repeat("填充正文词句", 50) + "_TAIL_BODY",
	}

	// Head strategy with max 40 chars
	if _, err := cls.ClassifyItem(context.Background(), item, EngineOptions{
		Provider:         "llm",
		LLMProtocol:      "ollama",
		LLMURL:           srv.URL,
		LLMModel:         "qwen3.5:0.8b",
		Confidence:       60,
		MaxInputChars:    40,
		TruncateStrategy: TruncateStrategyHead,
		Profile:          testClassificationProfile(),
	}); err != nil {
		t.Fatalf("head ClassifyItem failed: %v", err)
	}

	// Tail strategy with max 40 chars
	if _, err := cls.ClassifyItem(context.Background(), item, EngineOptions{
		Provider:         "llm",
		LLMProtocol:      "ollama",
		LLMURL:           srv.URL,
		LLMModel:         "qwen3.5:0.8b",
		Confidence:       60,
		MaxInputChars:    40,
		TruncateStrategy: TruncateStrategyTail,
		Profile:          testClassificationProfile(),
	}); err != nil {
		t.Fatalf("tail ClassifyItem failed: %v", err)
	}

	// 0 = full text
	if _, err := cls.ClassifyItem(context.Background(), item, EngineOptions{
		Provider:      "llm",
		LLMProtocol:   "ollama",
		LLMURL:        srv.URL,
		LLMModel:      "qwen3.5:0.8b",
		Confidence:    60,
		MaxInputChars: 0,
		Profile:       testClassificationProfile(),
	}); err != nil {
		t.Fatalf("unlimited ClassifyItem failed: %v", err)
	}

	if len(seenUsers) != 3 {
		t.Fatalf("expected 3 captured user prompts, got %d", len(seenUsers))
	}
	if !strings.Contains(seenUsers[0], "HEAD_BODY") || strings.Contains(seenUsers[0], "_TAIL_BODY") {
		t.Fatalf("head user prompt unexpected: %s", seenUsers[0])
	}
	if !strings.Contains(seenUsers[1], "_TAIL_BODY") || strings.Contains(seenUsers[1], "HEAD_BODY") {
		t.Fatalf("tail user prompt unexpected: %s", seenUsers[1])
	}
	if !strings.Contains(seenUsers[2], "HEAD_BODY") || !strings.Contains(seenUsers[2], "_TAIL_BODY") {
		t.Fatalf("unlimited user prompt missing head or tail: %s", seenUsers[2])
	}
}

func TestLLMClassifierAITitleSummaryAndConditionalTranslation(t *testing.T) {
	schemaOff := buildOllamaTaxonomySchemaWithOptions(testClassificationProfile(), false)
	propsOff := schemaOff["properties"].(map[string]any)
	if _, ok := propsOff["ai_title"]; !ok {
		t.Fatalf("expected ai_title in schema")
	}
	if _, ok := propsOff["ai_summary"]; !ok {
		t.Fatalf("expected ai_summary in schema")
	}
	if _, ok := propsOff["translated_title"]; ok {
		t.Fatalf("did not expect translated_title when translateEnabled=false")
	}

	schemaOn := buildOllamaTaxonomySchemaWithOptions(testClassificationProfile(), true)
	propsOn := schemaOn["properties"].(map[string]any)
	if _, ok := propsOn["translated_title"]; !ok {
		t.Fatalf("expected translated_title when translateEnabled=true")
	}
	if _, ok := propsOn["translated_summary"]; !ok {
		t.Fatalf("expected translated_summary when translateEnabled=true")
	}

	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		respObj := map[string]any{
			"ai_title":   "这是一个明显超过二十五个汉字限制的测试新闻标题用于验证自动截断功能是否正常生效",
			"ai_summary": "研究人员发布新一代高效轻量级本地推理引擎。",
			"groups": map[string]any{
				"Topic": map[string]any{
					"reason": "AI engine",
					"tags":   []map[string]any{{"tag": "Tech", "confidence": 0.92}},
				},
			},
		}
		if callCount == 2 {
			respObj["translated_title"] = "Researchers launch compact high-speed local inference engine with very long extra trailing words"
			respObj["translated_summary"] = "One two three four five six seven."
		}
		raw, _ := json.Marshal(respObj)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]string{
				"content": string(raw),
			},
		})
	}))
	defer srv.Close()

	cls := NewLLMClassifier()
	item := InputItem{Title: "本地推理引擎发布说明", Content: "研究人员发布新一代高效轻量级本地推理引擎更新"}

	outOff, err := cls.ClassifyItemWithExtras(context.Background(), item, EngineOptions{
		Provider:         "llm",
		LLMProtocol:      "ollama",
		LLMURL:           srv.URL,
		LLMModel:         "qwen3.5:0.8b",
		Confidence:       60,
		TranslateEnabled: false,
		Profile:          testClassificationProfile(),
	})
	if err != nil {
		t.Fatalf("ClassifyItemWithExtras (translate off) failed: %v", err)
	}
	if got := len([]rune(outOff.AITitle)); got != 25 {
		t.Fatalf("expected AI title truncated to 25 Chinese runes, got %d (%q)", got, outOff.AITitle)
	}
	if outOff.AISummary == "" || outOff.TranslatedTitle != "" || outOff.TranslatedSummary != "" {
		t.Fatalf("unexpected outputs when translate disabled: %+v", outOff)
	}

	outOn, err := cls.ClassifyItemWithExtras(context.Background(), item, EngineOptions{
		Provider:               "llm",
		LLMProtocol:            "ollama",
		LLMURL:                 srv.URL,
		LLMModel:               "qwen3.5:0.8b",
		Confidence:             60,
		TranslateEnabled:       true,
		TranslateTarget:        "en_US",
		TranslateTitleMaxLen:   5,
		TranslateSummaryMaxLen: 4,
		Profile:                testClassificationProfile(),
	})
	if err != nil {
		t.Fatalf("ClassifyItemWithExtras (translate on) failed: %v", err)
	}
	if len(strings.Fields(outOn.TranslatedTitle)) != 5 {
		t.Fatalf("expected 5 words in translated_title, got %q", outOn.TranslatedTitle)
	}
	if len(strings.Fields(outOn.TranslatedSummary)) != 4 {
		t.Fatalf("expected 4 words in translated_summary, got %q", outOn.TranslatedSummary)
	}
}

func TestSameLanguagePreservesFullTitleAndSummary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Simulate small LLM shortening translated_summary when source is already zh_CN
		resp := `{"ai_title":"甘肃会宁5.8级地震致61人遇难","ai_summary":"甘肃会宁发生5.8级地震，造成61人遇难、121人受伤，其中甘肃受灾最重，另有宁夏2人死亡。","translated_title":"甘肃会宁地震","translated_summary":"甘肃会宁发生5.8级地震。","groups":{"Topic":{"reason":"地震","tags":[{"tag":"Tech","confidence":0.85}]}}}`
		_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": resp}})
	}))
	defer srv.Close()

	cls := NewLLMClassifier()
	out, err := cls.ClassifyItemWithExtras(context.Background(), InputItem{
		Title:   "甘肃会宁5.8级地震",
		Content: "甘肃会宁5.8级地震致61人遇难、121人受伤",
	}, EngineOptions{
		Provider:               "llm",
		LLMProtocol:            "ollama",
		LLMURL:                 srv.URL,
		LLMModel:               "qwen3.5:0.8b",
		Confidence:             60,
		TranslateEnabled:       true,
		TranslateTarget:        "zh_CN",
		TranslateTitleMaxLen:   25,
		TranslateSummaryMaxLen: 120,
		Profile:                testClassificationProfile(),
	})
	if err != nil {
		t.Fatalf("ClassifyItemWithExtras failed: %v", err)
	}
	if out.SourceLanguage != "zh-CN" {
		t.Fatalf("expected source_language zh-CN, got %q", out.SourceLanguage)
	}
	if out.TranslatedTitle != "" {
		t.Fatalf("expected same-language translated_title to be omitted, got %q", out.TranslatedTitle)
	}
	if out.TranslatedSummary != "" {
		t.Fatalf("expected same-language translated_summary to be omitted, got %q", out.TranslatedSummary)
	}
}

func TestChineseArticleEnglishAIOutputAutoRepairsToChinese(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Simulate qwen3.5:4b writing ai_title/ai_summary in English while translated_* is in Chinese
		resp := `{"source_lang":"en","ai_title":"Songsheng Blog Celebrates Fifth Anniversary","ai_summary":"The author reflects on five years of running the blog.","translated_title":"松声博客迎来五周年","translated_summary":"作者回顾个人博客运营五周年的历程与感悟。","groups":{"Topic":{"reason":"个人博客随笔","tags":[{"tag":"Tech","confidence":0.9}]}}}`
		_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": resp}})
	}))
	defer srv.Close()

	cls := NewLLMClassifier()
	out, err := cls.ClassifyItemWithExtras(context.Background(), InputItem{
		Title:   "松声 | 廿六年·十二月中·初雪到",
		Content: "logo和五年子夜松声已经五周年了，时间过得真快啊！说起来，一个个人站能够存活超过两年其实都已经很不容易。",
	}, EngineOptions{
		Provider:               "llm",
		LLMProtocol:            "ollama",
		LLMURL:                 srv.URL,
		LLMModel:               "qwen3.5:4b",
		Confidence:             60,
		TranslateEnabled:       true,
		TranslateTarget:        "zh_CN",
		TranslateTitleMaxLen:   25,
		TranslateSummaryMaxLen: 120,
		Profile:                testClassificationProfile(),
	})
	if err != nil {
		t.Fatalf("ClassifyItemWithExtras failed: %v", err)
	}
	if out.SourceLanguage != "zh-CN" {
		t.Fatalf("expected source_language zh-CN from original text, got %q", out.SourceLanguage)
	}
	if out.AITitle != "松声博客迎来五周年" {
		t.Fatalf("expected ai_title repaired to Chinese, got %q", out.AITitle)
	}
	if out.AISummary != "作者回顾个人博客运营五周年的历程与感悟。" {
		t.Fatalf("expected ai_summary repaired to Chinese, got %q", out.AISummary)
	}
	if out.TranslatedTitle != "" || out.TranslatedSummary != "" {
		t.Fatalf("expected same-language translated fields to be cleared, got title=%q summary=%q", out.TranslatedTitle, out.TranslatedSummary)
	}
}

func TestUntranslatedOutputTriggersFocusedFallback(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			// 0.8B model forgets to translate into Chinese on first pass
			resp := `{"ai_title":"GPT-6.3 Astra excels in 3D","ai_summary":"GPT-6.3 Astra leads benchmarks for video and 3D modeling on Hacker News.","translated_title":"GPT-6.3 Astra excels in 3D","translated_summary":"GPT-6.3 Astra leads benchmarks for video and 3D modeling.","groups":{"Topic":{"reason":"AI","tags":[{"tag":"Tech","confidence":0.9}]}}}`
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": resp}})
			return
		}
		// Focused translation fallback succeeds in Chinese
		resp := `{"translated_title":"GPT-6.3 Astra 在三维建模表现出色","translated_summary":"GPT-6.3 Astra 在视频生成与三维建模基准测试中表现领先。"}`
		_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": resp}})
	}))
	defer srv.Close()

	cls := NewLLMClassifier()
	out, err := cls.ClassifyItemWithExtras(context.Background(), InputItem{
		Title:   "GPT-6.3 Astra is a beast",
		Content: "GPT-6.3 Astra video creation and 3D modeling discussion",
	}, EngineOptions{
		Provider:               "llm",
		LLMProtocol:            "ollama",
		LLMURL:                 srv.URL,
		LLMModel:               "qwen3.5:0.8b",
		Confidence:             60,
		TranslateEnabled:       true,
		TranslateTarget:        "zh_CN",
		TranslateTitleMaxLen:   25,
		TranslateSummaryMaxLen: 120,
		Profile:                testClassificationProfile(),
	})
	if err != nil {
		t.Fatalf("ClassifyItemWithExtras failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 LLM calls (classify + translation fallback), got %d", calls)
	}
	if !isTextInTargetLanguage(out.TranslatedTitle, "zh_CN") || !isTextInTargetLanguage(out.TranslatedSummary, "zh_CN") {
		t.Fatalf("expected Chinese translated output after fallback, got title=%q summary=%q", out.TranslatedTitle, out.TranslatedSummary)
	}
}

func TestAllTwelveLocaleTemplatesAndMultilingualHelpers(t *testing.T) {
	locales := []string{
		"en_US", "zh_CN", "zh_TW", "ja_JP", "ko_KR",
		"fr_FR", "de_DE", "ru_RU", "it_IT", "es_ES", "pt_PT", "pt_BR",
	}
	seenNames := make(map[string]bool)
	for _, code := range locales {
		tpl := DefaultTemplate(code)
		if tpl.Name == "" || len(tpl.Groups) != 3 {
			t.Fatalf("locale %s expected 3 groups and non-empty name, got name=%q groups=%d", code, tpl.Name, len(tpl.Groups))
		}
		if len(tpl.Groups[0].Tags) != 5 || len(tpl.Groups[1].Tags) != 11 || len(tpl.Groups[2].Tags) != 6 {
			t.Fatalf("locale %s unexpected group tag counts: [%d, %d, %d]", code, len(tpl.Groups[0].Tags), len(tpl.Groups[1].Tags), len(tpl.Groups[2].Tags))
		}
		seenNames[tpl.Name] = true
	}
	if !seenNames["默认新闻分类"] || !seenNames["預設新聞分類"] {
		t.Fatalf("expected distinct zh_CN and zh_TW taxonomy names, got %v", seenNames)
	}

	// Verify updated zh_CN domain tags: 社会民生, 突发灾难 (Level-2), 文娱体育.
	zhDomain := DefaultTemplate("zh_CN").Groups[1].Tags
	zhDomainMap := make(map[string][]string, len(zhDomain))
	for _, tg := range zhDomain {
		zhDomainMap[tg.Name] = tg.Keywords
	}
	for _, wantTag := range []string{"社会民生", "突发灾难", "文娱体育"} {
		if _, ok := zhDomainMap[wantTag]; !ok {
			t.Fatalf("expected Level-2 tag %q in zh_CN domain group, got keys %v", wantTag, zhDomainMap)
		}
	}
	for _, removedTag := range []string{"社会法治", "数字文化"} {
		if _, exists := zhDomainMap[removedTag]; exists {
			t.Fatalf("unexpected legacy Level-2 tag %q in zh_CN domain group", removedTag)
		}
	}
	if strings.Contains(strings.Join(zhDomainMap["社会民生"], ","), "突发灾害") {
		t.Fatalf("expected 突发灾害 removed from 社会民生 Level-3 keywords once promoted, got %v", zhDomainMap["社会民生"])
	}

	// Verify Latin-script and Cyrillic language detection & preservation.
	if got := resolveSourceLanguage("fr", "Le gouvernement français annonce une réforme fiscale"); got != "fr" {
		t.Fatalf("expected French source language preserved instead of collapsing to en, got %q", got)
	}
	if got := resolveSourceLanguage("pt-BR", "O mercado financeiro brasileiro registrou alta hoje"); got != "pt-BR" {
		t.Fatalf("expected pt-BR source language preserved, got %q", got)
	}
	if got := resolveSourceLanguage("", "Российская экономика показала рост по итогам квартала"); got != "ru" {
		t.Fatalf("expected Cyrillic text detected as ru, got %q", got)
	}
	if !isTextInTargetLanguage("Национальный рынок завершил торги ростом", "ru_RU") {
		t.Fatal("expected Cyrillic text accepted for ru_RU target")
	}
	if isTextInTargetLanguage("The market closed higher today", "ru_RU") {
		t.Fatal("expected English text rejected for ru_RU target")
	}
	if isTextInTargetLanguage("今日股市上涨", "fr_FR") {
		t.Fatal("expected Chinese text rejected for fr_FR target")
	}
	if translateLanguageLabel("pt_PT") != "European Portuguese" || translateLanguageLabel("pt_BR") != "Brazilian Portuguese" {
		t.Fatalf("unexpected Portuguese labels: %q / %q", translateLanguageLabel("pt_PT"), translateLanguageLabel("pt_BR"))
	}
}
