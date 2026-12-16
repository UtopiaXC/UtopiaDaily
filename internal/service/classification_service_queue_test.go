package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/classification"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupClassificationQueueTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Discard,
	})
	if err != nil {
		t.Fatalf("failed opening sqlite memory db: %v", err)
	}
	err = db.AutoMigrate(
		&model.SystemConfig{},
		&model.Module{},
		&model.ScraperResult{},
		&model.TagProfile{},
		&model.TagGroup{},
		&model.Tag{},
		&model.TagKeyword{},
		&model.ScraperResultTag{},
		&model.ScraperResultTagKeyword{},
		&model.ModuleClassificationConfig{},
		&model.ClassificationTask{},
		&model.ClassificationTaskAttempt{},
		&model.LLMModelProfile{},
	)
	if err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}
	return db
}

func TestClassificationQueueZeroTagsMarksFailedAndTaskDetailShowsTagsAndError(t *testing.T) {
	db := setupClassificationQueueTestDB(t)
	cfgRepo := repository.NewConfigRepository(db)
	clsRepo := repository.NewClassificationRepository(db)

	var mode atomic.Int32 // 0 = low confidence (0 tags), 1 = semantic match
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if mode.Load() == 0 {
			_, _ = w.Write([]byte(`{"message":{"content":"{\"tags\":[{\"group\":\"Topic\",\"tag\":\"Finance\",\"confidence\":0.25,\"reason\":\"weak fit\"}]}"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"message":{"content":"{\"tags\":[{\"group\":\"Topic\",\"tag\":\"Finance\",\"confidence\":0.88,\"reason\":\"Discusses monetary policy and interest rates\"}]}"}}`))
	}))
	defer srv.Close()

	if err := cfgRepo.SetMany(map[string]string{
		"classification_provider":     "llm",
		"classification_confidence":   "60",
		"classification_llm_protocol": "ollama",
		"classification_llm_url":      srv.URL,
		"classification_llm_model":    "qwen3.5:0.8b",
	}); err != nil {
		t.Fatalf("seed system configs failed: %v", err)
	}

	if err := db.Create(&model.Module{
		ID:      "telegram_channel",
		Kind:    model.ModuleKindScraper,
		Source:  model.ModuleSourceBuiltin,
		NameKey: "module.telegram_channel.name",
		Version: "0.2.0",
		Enabled: true,
	}).Error; err != nil {
		t.Fatalf("seed module failed: %v", err)
	}

	_, err := clsRepo.CreateProfile(repository.ProfileSaveInput{
		Name:      "Default Profile",
		IsDefault: true,
		Groups: []repository.ProfileGroupInput{
			{
				Name:          "Topic",
				SelectionMode: "single",
				MaxResults:    1,
				Tags: []repository.ProfileTagInput{
					{
						Name:        "Finance",
						Description: "Markets and macroeconomy",
						Keywords:    []string{"GDP", "Fed"},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	now := time.Now().UTC()
	res := model.ScraperResult{
		ModuleID:         "telegram_channel",
		Fingerprint:      "fp-test-1",
		Title:            "Central Bank Policy Update",
		Summary:          "Interest rate guidance shifted overnight.",
		Source:           "FinWire",
		Author:           "Editor",
		FromURL:          "https://example.com/news/1",
		Content:          "Policy makers signaled steadier liquidity conditions for commercial banks.",
		ContentType:      "markdown",
		RenderType:       "markdown",
		DatetimeReleased: now,
		CreatedAt:        now,
	}
	if err := db.Create(&res).Error; err != nil {
		t.Fatalf("create article failed: %v", err)
	}

	added, err := clsRepo.EnqueueResults([]struct {
		ResultID uint
		ModuleID string
	}{{ResultID: res.ID, ModuleID: "telegram_channel"}})
	if err != nil || added != 1 {
		t.Fatalf("EnqueueResults = (%d, %v), want (1, nil)", added, err)
	}

	svc := NewClassificationService(clsRepo, cfgRepo, nil, nil, nil)
	if _, err := svc.CreateLLMProfile(model.LLMModelProfile{
		DisplayName:   "test-ollama",
		Protocol:      "ollama",
		BaseURL:       srv.URL,
		ModelName:     "qwen3.5:0.8b",
		Enabled:       true,
		Confidence:    60,
		MaxInputChars: 4000,
	}); err != nil {
		t.Fatalf("CreateLLMProfile failed: %v", err)
	}

	// Run 1: LLM returns only below-threshold candidate -> MUST fail, never complete with 0 tags.
	if !svc.processOne(context.Background()) {
		t.Fatal("expected processOne to process queued task")
	}
	items, _, err := svc.ListQueueTasks("all", 1, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListQueueTasks failed: %v, len=%d", err, len(items))
	}
	task := items[0]
	if task.Status != model.ClassTaskFailed {
		t.Fatalf("expected failed status when 0 tags exceed threshold, got %q (err=%q)", task.Status, task.ErrorMessage)
	}
	if task.AssignedTagsCount != 0 || !strings.Contains(task.ErrorMessage, "confidence threshold") {
		t.Fatalf("expected 0 assigned tags and threshold diagnostic error, got count=%d err=%q", task.AssignedTagsCount, task.ErrorMessage)
	}

	detailFail, err := svc.GetQueueTaskDetail(task.ID)
	if err != nil {
		t.Fatalf("GetQueueTaskDetail (failed) error: %v", err)
	}
	if detailFail.Article == nil || detailFail.Article.Title != "Central Bank Policy Update" {
		t.Fatalf("expected article metadata in detail view, got %+v", detailFail.Article)
	}
	if len(detailFail.AssignedTags) != 0 {
		t.Fatalf("expected 0 assigned tags in detail view on failure, got %d", len(detailFail.AssignedTags))
	}

	// Retry and run 2: LLM classifies semantically without keyword hits -> completed + assigned tags visible in detail.
	mode.Store(1)
	if err := svc.RetryTask(task.ID); err != nil {
		t.Fatalf("RetryTask failed: %v", err)
	}
	if !svc.processOne(context.Background()) {
		t.Fatal("expected processOne to process retried task")
	}

	detailOK, err := svc.GetQueueTaskDetail(task.ID)
	if err != nil {
		t.Fatalf("GetQueueTaskDetail (completed) error: %v", err)
	}
	if detailOK.Status != model.ClassTaskCompleted || detailOK.AssignedTagsCount != 1 {
		t.Fatalf("expected completed task with 1 tag, got status=%s count=%d err=%q", detailOK.Status, detailOK.AssignedTagsCount, detailOK.ErrorMessage)
	}
	if len(detailOK.AssignedTags) != 1 {
		t.Fatalf("expected 1 assigned tag detail, got %+v", detailOK.AssignedTags)
	}
	gotTag := detailOK.AssignedTags[0]
	if gotTag.GroupName != "Topic" || gotTag.TagName != "Finance" || gotTag.Provider != "llm" || gotTag.Confidence != 0.88 {
		t.Fatalf("unexpected assigned tag detail: %+v", gotTag)
	}

	if _, missingErr := svc.GetQueueTaskDetail(999999); missingErr == nil {
		t.Fatal("expected 404 error for nonexistent queue task detail")
	}
}

func TestClassificationTextLimitConfigAndModuleOverride(t *testing.T) {
	db := setupClassificationQueueTestDB(t)
	cfgRepo := repository.NewConfigRepository(db)
	clsRepo := repository.NewClassificationRepository(db)
	modRepo := repository.NewModuleRepository(db)
	cfgSvc := NewConfigService(cfgRepo, nil, nil, nil, nil, nil, nil)
	clsSvc := NewClassificationService(clsRepo, cfgRepo, modRepo, nil, nil)

	if err := db.Create(&model.Module{
		ID:      "telegram_channel",
		Kind:    model.ModuleKindScraper,
		Source:  model.ModuleSourceBuiltin,
		NameKey: "module.telegram_channel.name",
		Version: "0.2.0",
		Enabled: true,
	}).Error; err != nil {
		t.Fatalf("seed module failed: %v", err)
	}

	// Default fallback when config keys not yet set
	optsDefault, err := clsSvc.resolveEffectiveOptions("telegram_channel")
	if err != nil {
		t.Fatalf("resolveEffectiveOptions default failed: %v", err)
	}
	if optsDefault.MaxInputChars != 2000 || optsDefault.TruncateStrategy != "title_head_tail" {
		t.Fatalf("expected default limit=2000 strategy=title_head_tail, got limit=%d strategy=%q", optsDefault.MaxInputChars, optsDefault.TruncateStrategy)
	}

	// Validate ConfigService accepts 0 (unlimited) and rejects <0 or invalid strategy
	if err := cfgSvc.UpdateConfig("classification_max_input_chars", "-1", false); err == nil {
		t.Fatal("expected negative classification_max_input_chars to fail validation")
	}
	if err := cfgSvc.UpdateConfig("classification_truncate_strategy", "middle_only", false); err == nil {
		t.Fatal("expected unknown classification_truncate_strategy to fail validation")
	}
	if err := cfgSvc.UpdateBatchConfigs(map[string]any{
		"classification_max_input_chars":   "0",
		"classification_truncate_strategy": "tail",
	}, false); err != nil {
		t.Fatalf("UpdateBatchConfigs valid text settings failed: %v", err)
	}

	optsUnlimited, err := clsSvc.resolveEffectiveOptions("telegram_channel")
	if err != nil {
		t.Fatalf("resolveEffectiveOptions system unlimited failed: %v", err)
	}
	if optsUnlimited.MaxInputChars != 0 || optsUnlimited.TruncateStrategy != "tail" {
		t.Fatalf("expected system unlimited limit=0 strategy=tail, got limit=%d strategy=%q", optsUnlimited.MaxInputChars, optsUnlimited.TruncateStrategy)
	}

	// Module override keeps engine/profile/model selection clean while model limits live on the engine/model profile.
	llm1 := &model.LLMModelProfile{
		DisplayName:      "Primary Qwen",
		Protocol:         "ollama",
		BaseURL:          "http://127.0.0.1:11434",
		ModelName:        "qwen3.5:0.8b",
		Enabled:          true,
		Confidence:       65,
		MaxInputChars:    2000,
		TruncateStrategy: "head",
	}
	llm2 := &model.LLMModelProfile{
		DisplayName:      "Secondary Model",
		Protocol:         "ollama",
		BaseURL:          "http://127.0.0.1:11434",
		ModelName:        "qwen3.5:4b",
		Enabled:          true,
		Confidence:       80,
		MaxInputChars:    800,
		TruncateStrategy: "title_head_tail",
	}
	if err := clsRepo.CreateLLMProfile(llm1); err != nil {
		t.Fatalf("CreateLLMProfile llm1 failed: %v", err)
	}
	if err := clsRepo.CreateLLMProfile(llm2); err != nil {
		t.Fatalf("CreateLLMProfile llm2 failed: %v", err)
	}

	// Sync a module built-in taxonomy and verify it auto-binds module override cleanly.
	_ = db.Create(&model.Module{
		ID:      "bangumi_anime",
		Kind:    model.ModuleKindScraper,
		Source:  model.ModuleSourceExternal,
		NameKey: "Bangumi",
		Enabled: true,
	}).Error
	if err := clsSvc.SyncModuleTaxonomyProfile("bangumi_anime", "0.0.1", "zh_CN", &module.TaxonomySpec{
		Name: "Bangumi Taxonomy",
		NameI18n: map[string]string{
			"zh_CN": "番剧内置分类",
			"en_US": "Bangumi Taxonomy",
		},
		Groups: []module.TaxonomyGroupSpec{
			{
				Name:          "Format",
				NameI18n:      map[string]string{"zh_CN": "放送形式"},
				SelectionMode: "single",
				MaxResults:    1,
				Tags: []module.TaxonomyTagSpec{
					{Name: "TV", NameI18n: map[string]string{"zh_CN": "TV新番"}, Priority: 10, Keywords: []string{"TV", "新番"}},
				},
			},
		},
	}); err != nil {
		t.Fatalf("SyncModuleTaxonomyProfile failed: %v", err)
	}
	bangumiCfg, err := clsSvc.GetModuleConfig("bangumi_anime")
	if err != nil || !bangumiCfg.OverrideSystem || bangumiCfg.Provider != "system" || bangumiCfg.ProfileID == nil {
		t.Fatalf("expected auto-linked module taxonomy override, got %+v err=%v", bangumiCfg, err)
	}

	if err := cfgSvc.UpdateConfig("classification_max_input_chars", "3500", false); err != nil {
		t.Fatalf("set system limit=3500 failed: %v", err)
	}
	if err := clsSvc.SaveModuleConfig("telegram_channel", ModuleClassificationConfigView{
		OverrideSystem: true,
		Provider:       "llm",
		ProfileID:      bangumiCfg.ProfileID,
		LLMProfileID:   &llm2.ID,
	}); err != nil {
		t.Fatalf("SaveModuleConfig failed: %v", err)
	}
	view, err := clsSvc.GetModuleConfig("telegram_channel")
	if err != nil {
		t.Fatalf("GetModuleConfig failed: %v", err)
	}
	if view.Provider != "llm" || view.LLMProfileID == nil || *view.LLMProfileID != llm2.ID || view.ProfileID == nil || *view.ProfileID != *bangumiCfg.ProfileID {
		t.Fatalf("unexpected saved module override view: %+v", view)
	}
	cands := clsSvc.resolveLLMModelCandidates("telegram_channel")
	if len(cands) != 1 || cands[0].ID != llm2.ID {
		t.Fatalf("expected pinned LLM model llm2 (%d), got %+v", llm2.ID, cands)
	}
	optsPin, err := clsSvc.resolveEffectiveOptions("telegram_channel")
	if err != nil {
		t.Fatalf("resolveEffectiveOptions failed: %v", err)
	}
	if optsPin.Provider != "llm" || optsPin.Profile.Name != "番剧内置分类" {
		t.Fatalf("expected pinned profile name 番剧内置分类 and provider llm, got provider=%q profile=%q", optsPin.Provider, optsPin.Profile.Name)
	}
}

func TestLoadDefaultProfileTemplateUpdatesNameAndAvoidsUniqueConstraint(t *testing.T) {
	db := setupClassificationQueueTestDB(t)
	cfgRepo := repository.NewConfigRepository(db)
	clsRepo := repository.NewClassificationRepository(db)
	modRepo := repository.NewModuleRepository(db)
	clsSvc := NewClassificationService(clsRepo, cfgRepo, modRepo, nil, nil)

	prof, err := clsRepo.CreateProfile(repository.ProfileSaveInput{
		Name:        "Default News Taxonomy",
		Description: "Old description",
		IsDefault:   true,
		Groups: []repository.ProfileGroupInput{
			{
				Name:          "体裁",
				Description:   "Legacy duplicate group name",
				SelectionMode: "single",
				MaxResults:    1,
				Tags: []repository.ProfileTagInput{
					{Name: "News", Priority: 10, Keywords: []string{"news"}},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("seed profile failed: %v", err)
	}

	// Reload zh_CN when a "体裁" group already exists (regression for UNIQUE constraint error).
	updatedZh, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "zh_CN")
	if err != nil {
		t.Fatalf("LoadDefaultProfileTemplate(zh_CN) failed: %v", err)
	}
	if updatedZh.Name == "Default News Taxonomy" || strings.TrimSpace(updatedZh.Description) == "Old description" {
		t.Fatalf("expected zh_CN profile name and description to update, got name=%q desc=%q", updatedZh.Name, updatedZh.Description)
	}
	if len(updatedZh.Groups) != 3 || updatedZh.Groups[0].Name != "体裁" {
		t.Fatalf("expected 3 groups starting with 体裁, got %+v", updatedZh.Groups)
	}

	// Switch to en_US and verify name updates back cleanly.
	updatedEn, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "en_US")
	if err != nil {
		t.Fatalf("LoadDefaultProfileTemplate(en_US) failed: %v", err)
	}
	if updatedEn.Name != "Default News Taxonomy" || len(updatedEn.Groups) != 3 || updatedEn.Groups[0].Name != "Genre" {
		t.Fatalf("expected en_US Default News Taxonomy with Genre first, got name=%q groups=%+v", updatedEn.Name, updatedEn.Groups)
	}

	// Switch back to zh_CN a second time to ensure repeated reloads succeed cleanly.
	updatedZhAgain, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "zh_CN")
	if err != nil {
		t.Fatalf("second LoadDefaultProfileTemplate(zh_CN) failed: %v", err)
	}
	if updatedZhAgain.Name == "Default News Taxonomy" || len(updatedZhAgain.Groups) != 3 {
		t.Fatalf("unexpected second zh_CN reload result: name=%q groups=%d", updatedZhAgain.Name, len(updatedZhAgain.Groups))
	}

	// Empty locale parameter falls back to SystemConfig default_locale.
	if err := cfgRepo.Set("default_locale", "zh_CN"); err != nil {
		t.Fatalf("set default_locale failed: %v", err)
	}
	if _, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "en_US"); err != nil {
		t.Fatalf("switch to en_US before fallback test failed: %v", err)
	}
	fallbackRes, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "")
	if err != nil {
		t.Fatalf("LoadDefaultProfileTemplate empty locale fallback failed: %v", err)
	}
	if fallbackRes.Name == "Default News Taxonomy" || len(fallbackRes.Groups) != 3 || fallbackRes.Groups[0].Name != "体裁" {
		t.Fatalf("expected fallback to default_locale=zh_CN, got name=%q", fallbackRes.Name)
	}
}

func TestReplaceResultTagsStrictClosedSetLevel3Keywords(t *testing.T) {
	db := setupClassificationQueueTestDB(t)
	cfgRepo := repository.NewConfigRepository(db)
	clsRepo := repository.NewClassificationRepository(db)
	modRepo := repository.NewModuleRepository(db)
	clsSvc := NewClassificationService(clsRepo, cfgRepo, modRepo, nil, nil)

	prof, err := clsRepo.CreateProfile(repository.ProfileSaveInput{
		Name:      "Init",
		IsDefault: true,
	})
	if err != nil {
		t.Fatalf("seed profile failed: %v", err)
	}
	loaded, err := clsSvc.LoadDefaultProfileTemplate(prof.ID, "zh_CN")
	if err != nil {
		t.Fatalf("LoadDefaultProfileTemplate failed: %v", err)
	}

	var apacTagID uint
	for _, g := range loaded.Groups {
		if g.Name == "区域" {
			for _, tag := range g.Tags {
				if tag.Name == "亚太" {
					apacTagID = tag.ID
					break
				}
			}
		}
	}
	if apacTagID == 0 {
		t.Fatal("failed to locate 亚太 tag in zh_CN taxonomy template")
	}

	res := &model.ScraperResult{
		ModuleID:         "test_mod",
		Fingerprint:      "ext-closed-set-1",
		Title:            "日本科技新闻",
		Content:          "日本半导体产业发布新公告",
		DatetimeReleased: time.Now().UTC(),
	}
	if err := db.Create(res).Error; err != nil {
		t.Fatalf("create ScraperResult failed: %v", err)
	}

	err = clsRepo.ReplaceResultTags(res.ID, []classification.TagAssignment{
		{
			TagID:      apacTagID,
			Provider:   "llm",
			Confidence: 0.92,
			Keywords:   []string{"日本", "Faraday Future"},
		},
	}, false)
	if err != nil {
		t.Fatalf("ReplaceResultTags failed: %v", err)
	}

	var assignedKWs []model.ScraperResultTagKeyword
	if err := db.Preload("Keyword").Where("result_id = ?", res.ID).Find(&assignedKWs).Error; err != nil {
		t.Fatalf("query assigned keywords failed: %v", err)
	}
	if len(assignedKWs) != 1 || assignedKWs[0].Keyword.Keyword != "日本" {
		t.Fatalf("expected only preset keyword 日本 to be assigned, got %+v", assignedKWs)
	}

	var leakedCount int64
	if err := db.Model(&model.TagKeyword{}).Where("keyword = ?", "Faraday Future").Count(&leakedCount).Error; err != nil {
		t.Fatalf("query leaked keyword failed: %v", err)
	}
	if leakedCount != 0 {
		t.Fatalf("expected unlisted keyword Faraday Future never to enter tag_keywords, got count=%d", leakedCount)
	}
}
