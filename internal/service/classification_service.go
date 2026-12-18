package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/classification"
	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"gorm.io/gorm"
)

type QueueStatusView struct {
	WorkerState   string                `json:"worker_state"`
	Paused        bool                  `json:"paused"`
	CurrentTaskID uint64                `json:"current_task_id"`
	Stats         repository.QueueStats `json:"stats"`
	ModuleOptions []ModuleOptionDTO     `json:"module_options,omitempty"`
}

type ModuleClassificationConfigView struct {
	ModuleID         string `json:"module_id"`
	OverrideSystem   bool   `json:"override_system"`
	Provider         string `json:"provider"`
	ModelName        string `json:"model_name"`
	Confidence       int    `json:"confidence"`
	MaxInputChars    *int   `json:"max_input_chars"`
	TruncateStrategy string `json:"truncate_strategy"`
	ProfileID        *uint  `json:"profile_id"`
	LLMProfileID     *uint  `json:"llm_profile_id"`
	LLMProtocol      string `json:"llm_protocol"`
	LLMURL           string `json:"llm_url"`
	LLMAPIKey        string `json:"llm_api_key"`
	LLMModel         string `json:"llm_model"`
	LLMPrompt        string `json:"llm_prompt"`
}

const (
	ClassJobONNXEnv      = "onnx_env"
	ClassJobONNXDownload = "onnx_download"
	ClassJobOllamaPull   = "ollama_pull"

	ClassJobRunning   = "running"
	ClassJobCompleted = "completed"
	ClassJobFailed    = "failed"
	ClassJobCancelled = "cancelled"
)

type ClassificationJob struct {
	ID             string     `json:"id"`
	Kind           string     `json:"kind"`
	Target         string     `json:"target"`
	EndpointURL    string     `json:"endpoint_url,omitempty"`
	Status         string     `json:"status"`
	Stage          string     `json:"stage"`
	Message        string     `json:"message,omitempty"`
	CurrentItem    string     `json:"current_item,omitempty"`
	CompletedBytes int64      `json:"completed_bytes"`
	TotalBytes     int64      `json:"total_bytes"`
	Percent        float64    `json:"percent"`
	Indeterminate  bool       `json:"indeterminate"`
	Output         string     `json:"output,omitempty"`
	Error          string     `json:"error,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
}

type classJobEntry struct {
	job    ClassificationJob
	cancel context.CancelFunc
}

type ClassificationOverviewView struct {
	SystemProvider   string                            `json:"system_provider"`
	SystemConfidence int                               `json:"system_confidence"`
	ONNXEnv          classification.ONNXEnvStatus      `json:"onnx_env"`
	ONNXPresetGroups []classification.PresetModelGroup `json:"onnx_presets"`
	ONNXLocalModels  []classification.LocalONNXModel   `json:"onnx_local_models"`
	LLMPresetModels  []string                          `json:"llm_presets"`
	LLMModels        []model.LLMModelProfile           `json:"llm_models"`
	Queue            QueueStatusView                   `json:"queue"`
	Jobs             []ClassificationJob               `json:"jobs"`
}

type ClassificationService struct {
	clsRepo     *repository.ClassificationRepository
	cfgRepo     *repository.ConfigRepository
	modRepo     *repository.ModuleRepository
	scraperRepo *repository.ScraperRepository
	onnxMgr     *classification.ONNXManager
	llmCls      *classification.LLMClassifier
	proxySvc    *ProxyService
	bus         *event.Bus
	cfg         *config.Config

	bgCtx     context.Context
	bgCancel  context.CancelFunc
	startOnce sync.Once
	stopOnce  sync.Once
	doneCh    chan struct{}
	wakeCh    chan struct{}
	paused    atomic.Bool
	runningID atomic.Uint64

	jobsMu   sync.RWMutex
	jobs     map[string]*classJobEntry
	jobOrder []string
	jobSeq   atomic.Uint64
	jobsWG   sync.WaitGroup
}

func NewClassificationService(
	clsRepo *repository.ClassificationRepository,
	cfgRepo *repository.ConfigRepository,
	modRepo *repository.ModuleRepository,
	bus *event.Bus,
	cfg *config.Config,
) *ClassificationService {
	cacheDir := "cache"
	modelsDir := filepath.Join("data", "models")
	if cfg != nil {
		if cfg.Storage.CacheDir != "" {
			cacheDir = cfg.Storage.CacheDir
		}
		if cfg.Storage.ModelsDir != "" {
			modelsDir = cfg.Storage.ModelsDir
		}
	}
	bgCtx, bgCancel := context.WithCancel(context.Background())
	return &ClassificationService{
		clsRepo:  clsRepo,
		cfgRepo:  cfgRepo,
		modRepo:  modRepo,
		onnxMgr:  classification.NewONNXManager(cacheDir, filepath.Join(modelsDir, "onnx")),
		llmCls:   classification.NewLLMClassifier(),
		bus:      bus,
		cfg:      cfg,
		bgCtx:    bgCtx,
		bgCancel: bgCancel,
		wakeCh:   make(chan struct{}, 1),
		jobs:     make(map[string]*classJobEntry),
	}
}

func (s *ClassificationService) AttachScraperRepository(repo *repository.ScraperRepository) {
	s.scraperRepo = repo
}

func (s *ClassificationService) AttachProxyService(proxySvc *ProxyService) {
	s.proxySvc = proxySvc
}

func (s *ClassificationService) resolveGlobalProxyCtx(ctx context.Context) context.Context {
	if s.proxySvc != nil {
		return s.proxySvc.ResolveContextForGlobal(ctx)
	}
	return ctx
}

func parsePositiveInt(raw string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func (s *ClassificationService) Start() {
	s.startOnce.Do(func() {
		_ = s.onnxMgr.EnsureAssets()
		_ = s.clsRepo.ResetStaleRunning()

		if s.bgCtx == nil {
			s.bgCtx, s.bgCancel = context.WithCancel(context.Background())
		}
		s.doneCh = make(chan struct{})

		go s.workerLoop(s.bgCtx)

		if sysMap, err := s.cfgRepo.GetMap(); err == nil {
			if strings.EqualFold(strings.TrimSpace(sysMap["classification_provider"]), "onnx") && !s.onnxMgr.EnvStatus().Ready {
				s.StartPrepareONNXEnvJob()
			}
		}
	})
}

func (s *ClassificationService) Stop() {
	s.stopOnce.Do(func() {
		if s.bgCancel != nil {
			s.bgCancel()
		}
		if s.doneCh != nil {
			<-s.doneCh
		}
		s.jobsWG.Wait()
	})
}

func (s *ClassificationService) Wake() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func (s *ClassificationService) PauseWorker() {
	s.paused.Store(true)
}

func (s *ClassificationService) ResumeWorker() {
	s.paused.Store(false)
	s.Wake()
}

func (s *ClassificationService) WorkerState() (string, uint64) {
	if s.paused.Load() {
		return "paused", s.runningID.Load()
	}
	if cur := s.runningID.Load(); cur > 0 {
		return "running", cur
	}
	return "idle", 0
}

func (s *ClassificationService) workerLoop(ctx context.Context) {
	defer close(s.doneCh)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	idleTicks := 0
	for {
		if ctx.Err() != nil {
			return
		}
		didWork := false
		if !s.paused.Load() {
			for s.processBatchOrNext(s.resolveGlobalProxyCtx(ctx)) {
				didWork = true
				if ctx.Err() != nil || s.paused.Load() {
					break
				}
			}
		}
		if didWork {
			idleTicks = 0
		} else {
			idleTicks++
		}

		// Poll every 1s while batch_waiting tasks exist so fixed_delay triggers accurately; otherwise wake every 5s.
		select {
		case <-ctx.Done():
			return
		case <-s.wakeCh:
			idleTicks = 0
		case <-ticker.C:
			if idleTicks%5 != 0 {
				stats, err := s.clsRepo.GetQueueStats()
				if err != nil || stats.BatchWaiting == 0 {
					continue
				}
			}
		}
	}
}

func (s *ClassificationService) resolveModuleTagProfileID(moduleID string) uint {
	if moduleID != "" {
		if modCfg, err := s.clsRepo.GetModuleConfig(moduleID); err == nil && modCfg != nil && modCfg.OverrideSystem && modCfg.ProfileID != nil && *modCfg.ProfileID > 0 {
			return *modCfg.ProfileID
		}
	}
	if p, err := s.clsRepo.GetDefaultProfile(); err == nil && p != nil {
		return p.ID
	}
	return 0
}

func (s *ClassificationService) processBatchOrNext(ctx context.Context) bool {
	queued, err := s.clsRepo.ListQueuedPendingAndWaiting(200)
	if err != nil || len(queued) == 0 {
		return false
	}

	head := queued[0]
	if head.Result == nil {
		return s.processOne(ctx)
	}
	headOpts, optErr := s.resolveEffectiveOptions(head.ModuleID)
	if optErr != nil || headOpts.Provider != "llm" {
		return s.processOne(ctx)
	}
	candidates := s.resolveLLMModelCandidates(head.ModuleID)
	if len(candidates) == 0 {
		return s.processOne(ctx)
	}
	primary := candidates[0]
	if !primary.BatchEnabled || primary.BatchSize <= 1 {
		return s.processOne(ctx)
	}

	batchSize := primary.BatchSize
	waitMode := primary.BatchWaitMode
	if waitMode == "" {
		waitMode = "immediate"
	}
	waitSec := primary.BatchWaitSeconds
	if waitSec <= 0 {
		waitSec = 10
	}

	// Group tasks sharing identical (LLMProfile.ID, TagProfileID) so a batch shares one prompt & target model.
	type batchKey struct {
		llmProfileID uint
		tagProfileID uint
	}
	type profileGroup struct {
		key        batchKey
		candidates []model.LLMModelProfile
		tasks      []model.ClassificationTask
		oldestAt   time.Time
	}
	groupIdx := make(map[batchKey]int)
	var groups []profileGroup
	for _, t := range queued {
		if t.Result == nil {
			continue
		}
		opts, oErr := s.resolveEffectiveOptions(t.ModuleID)
		if oErr != nil || opts.Provider != "llm" {
			continue
		}
		tCands := s.resolveLLMModelCandidates(t.ModuleID)
		if len(tCands) == 0 || !tCands[0].BatchEnabled || tCands[0].BatchSize <= 1 {
			continue
		}
		k := batchKey{
			llmProfileID: tCands[0].ID,
			tagProfileID: s.resolveModuleTagProfileID(t.ModuleID),
		}
		idx, ok := groupIdx[k]
		if !ok {
			groupIdx[k] = len(groups)
			groups = append(groups, profileGroup{
				key:        k,
				candidates: tCands,
				tasks:      []model.ClassificationTask{t},
				oldestAt:   t.CreatedAt,
			})
		} else {
			groups[idx].tasks = append(groups[idx].tasks, t)
			if t.CreatedAt.Before(groups[idx].oldestAt) {
				groups[idx].oldestAt = t.CreatedAt
			}
		}
	}

	var pendingToWait []uint
	for _, grp := range groups {
		gPrimary := grp.candidates[0]
		gBatchSize := gPrimary.BatchSize
		gWaitMode := gPrimary.BatchWaitMode
		if gWaitMode == "" {
			gWaitMode = "immediate"
		}
		gWaitSec := gPrimary.BatchWaitSeconds
		if gWaitSec <= 0 {
			gWaitSec = 10
		}
		ready := false
		switch gWaitMode {
		case "immediate":
			ready = len(grp.tasks) > 0
		case "wait_full":
			ready = len(grp.tasks) >= gBatchSize
		case "fixed_delay":
			ready = len(grp.tasks) >= gBatchSize || time.Since(grp.oldestAt) >= time.Duration(gWaitSec)*time.Second
		default:
			ready = len(grp.tasks) > 0
		}
		if ready {
			take := len(grp.tasks)
			if take > gBatchSize {
				take = gBatchSize
			}
			ids := make([]uint, 0, take)
			for i := 0; i < take; i++ {
				ids = append(ids, grp.tasks[i].ID)
			}
			claimed, claimErr := s.clsRepo.ClaimTasksBatching(ids, "llm", gPrimary.ModelName)
			if claimErr != nil || len(claimed) == 0 {
				return false
			}
			if len(claimed) == 1 {
				s.processClaimedTask(ctx, &claimed[0])
				return true
			}
			s.processClaimedBatch(ctx, claimed, grp.candidates)
			return true
		}
		for _, t := range grp.tasks {
			if t.Status == model.ClassTaskPending {
				pendingToWait = append(pendingToWait, t.ID)
			}
		}
	}
	_ = batchSize
	_ = waitMode
	_ = waitSec

	if len(pendingToWait) > 0 {
		_ = s.clsRepo.MarkTasksBatchWaiting(pendingToWait)
	}
	return false
}

func (s *ClassificationService) processClaimedBatch(
	ctx context.Context,
	claimed []model.ClassificationTask,
	candidates []model.LLMModelProfile,
) {
	if len(claimed) == 0 || len(candidates) == 0 {
		return
	}
	s.runningID.Store(uint64(claimed[0].ID))
	defer s.runningID.Store(0)

	baseOpts, optErr := s.resolveEffectiveOptions(claimed[0].ModuleID)
	if optErr != nil {
		for _, t := range claimed {
			_ = s.clsRepo.FailTask(t.ID, "llm", candidates[0].ModelName, optErr.Error())
		}
		return
	}

	items := make([]classification.InputItem, 0, len(claimed))
	for _, t := range claimed {
		if t.Result == nil {
			continue
		}
		items = append(items, classification.InputItem{
			ResultID:    t.Result.ID,
			Fingerprint: t.Result.Fingerprint,
			Title:       t.Result.Title,
			Summary:     t.Result.Summary,
			Content:     t.Result.Content,
			SourceName:  t.Result.Source,
		})
	}
	if len(items) == 0 {
		for _, t := range claimed {
			_ = s.clsRepo.SkipTask(t.ID, "article missing")
		}
		return
	}

	primary := candidates[0]
	runOpts := applyLLMProfileToOptions(baseOpts, primary)
	retries := primary.MaxRetries
	if retries < 0 {
		retries = 0
	}
	if retries > 3 {
		retries = 3
	}
	timeoutSec := primary.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 90
	}

	var batchOutputs []classification.ClassificationOutput
	var batchErr error
	attemptsUsed := 0
	for attempt := 0; attempt <= retries; attempt++ {
		if ctx.Err() != nil {
			batchErr = ctx.Err()
			break
		}
		attemptsUsed++
		started := time.Now().UTC()
		attemptCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
		outputs, err := s.llmCls.ClassifyBatchWithExtras(attemptCtx, items, runOpts)
		cancel()
		finished := time.Now().UTC()
		durMS := finished.Sub(started).Milliseconds()

		if err == nil && len(outputs) == len(claimed) {
			batchOutputs = outputs
			batchErr = nil
			for idx, t := range claimed {
				st := "success"
				eMsg := ""
				if len(outputs[idx].Tags) == 0 {
					st = "failed"
					eMsg = "no tags assigned"
				}
				s.recordAttempt(t.ID, attemptsUsed, "llm", runOpts.LLMProtocol, runOpts.LLMModel, &primary, st, durMS, eMsg, started, finished)
			}
			break
		}
		if err == nil {
			err = errors.New("batch output length mismatch")
		}
		batchErr = err
		for _, t := range claimed {
			s.recordAttempt(t.ID, attemptsUsed, "llm", runOpts.LLMProtocol, runOpts.LLMModel, &primary, "failed", durMS, err.Error(), started, finished)
		}
		if attempt < retries {
			select {
			case <-ctx.Done():
				batchErr = ctx.Err()
				break
			case <-time.After(800 * time.Millisecond):
			}
		}
	}

	if batchErr == nil && len(batchOutputs) == len(claimed) {
		for i, t := range claimed {
			out := batchOutputs[i]
			if len(out.Tags) == 0 && len(candidates) > 1 {
				s.emitLLMFallbackEvent(t.ID, t.ModuleID, primary.ModelName, candidates[1].ModelName, "no tags assigned in batch")
				fbOut, fbModel, fbTarget, fbErr := s.classifyWithLLMFallbackCandidates(ctx, t.ID, t.ModuleID, items[i], baseOpts, candidates[1:], attemptsUsed)
				if fbErr == nil && len(fbOut.Tags) > 0 {
					s.finalizeTaskExecution(&claimed[i], baseOpts, fbOut.Tags, fbOut.AITitle, fbOut.AISummary, fbOut.SourceLanguage, fbOut.TranslatedTitle, fbOut.TranslatedSummary, fbTarget, fbModel, nil)
					continue
				}
			}
			s.finalizeTaskExecution(&claimed[i], baseOpts, out.Tags, out.AITitle, out.AISummary, out.SourceLanguage, out.TranslatedTitle, out.TranslatedSummary, runOpts.TranslateTarget, runOpts.LLMModel, nil)
		}
		return
	}

	// Primary batch failed -> emit fallback warning and execute fallback profiles per task.
	if len(candidates) > 1 && s.bus != nil {
		errText := ""
		if batchErr != nil {
			errText = batchErr.Error()
		}
		s.emitLLMFallbackEvent(claimed[0].ID, claimed[0].ModuleID, primary.ModelName, candidates[1].ModelName, errText)
	}
	for i := range claimed {
		t := &claimed[i]
		if len(candidates) <= 1 {
			errText := "batch classification failed"
			if batchErr != nil {
				errText = batchErr.Error()
			}
			_ = s.clsRepo.FailTask(t.ID, "llm", runOpts.LLMModel, errText)
			continue
		}
		fbOut, fbModel, fbTarget, fbErr := s.classifyWithLLMFallbackCandidates(ctx, t.ID, t.ModuleID, items[i], baseOpts, candidates[1:], attemptsUsed)
		if fbModel == "" {
			fbModel = candidates[1].ModelName
		}
		s.finalizeTaskExecution(t, baseOpts, fbOut.Tags, fbOut.AITitle, fbOut.AISummary, fbOut.SourceLanguage, fbOut.TranslatedTitle, fbOut.TranslatedSummary, fbTarget, fbModel, fbErr)
	}
}

func (s *ClassificationService) processOne(ctx context.Context) bool {
	task, err := s.clsRepo.ClaimNextPending()
	if err != nil || task == nil {
		return false
	}
	s.processClaimedTask(ctx, task)
	return true
}

func (s *ClassificationService) processClaimedTask(ctx context.Context, task *model.ClassificationTask) {
	s.runningID.Store(uint64(task.ID))
	defer s.runningID.Store(0)

	if task.Result == nil {
		_ = s.clsRepo.SkipTask(task.ID, "article missing")
		return
	}

	opts, err := s.resolveEffectiveOptions(task.ModuleID)
	if err != nil {
		_ = s.clsRepo.FailTask(task.ID, opts.Provider, opts.ModelName, err.Error())
		return
	}

	if opts.Provider == "" || opts.Provider == "none" {
		_ = s.clsRepo.SkipTask(task.ID, "classification provider disabled")
		return
	}

	item := classification.InputItem{
		ResultID:    task.Result.ID,
		Fingerprint: task.Result.Fingerprint,
		Title:       task.Result.Title,
		Summary:     task.Result.Summary,
		Content:     task.Result.Content,
		SourceName:  task.Result.Source,
	}

	var assignments []classification.TagAssignment
	var aiTitle, aiSummary, sourceLang, transTitle, transSummary, transTarget string
	var runModel string
	var runErr error

	switch opts.Provider {
	case "onnx":
		runModel = opts.ModelName
		started := time.Now().UTC()
		assignments, runErr = s.onnxMgr.ClassifyItem(ctx, item, opts)
		finished := time.Now().UTC()
		st := "success"
		errMsg := ""
		if runErr != nil {
			st = "failed"
			errMsg = runErr.Error()
		} else if len(assignments) == 0 {
			st = "failed"
			errMsg = "no tags assigned"
		}
		s.recordAttempt(task.ID, 1, "onnx", "onnx", runModel, nil, st, finished.Sub(started).Milliseconds(), errMsg, started, finished)
	case "llm":
		clsOut, usedModel, usedTarget, llmErr := s.classifyWithLLMFallback(ctx, task.ID, task.ModuleID, item, opts)
		runModel = usedModel
		if runModel == "" {
			runModel = opts.LLMModel
		}
		assignments = clsOut.Tags
		aiTitle = clsOut.AITitle
		aiSummary = clsOut.AISummary
		sourceLang = clsOut.SourceLanguage
		transTitle = clsOut.TranslatedTitle
		transSummary = clsOut.TranslatedSummary
		transTarget = usedTarget
		runErr = llmErr
	default:
		_ = s.clsRepo.SkipTask(task.ID, "unsupported provider: "+opts.Provider)
		return
	}

	s.finalizeTaskExecution(task, opts, assignments, aiTitle, aiSummary, sourceLang, transTitle, transSummary, transTarget, runModel, runErr)
}

func (s *ClassificationService) finalizeTaskExecution(
	task *model.ClassificationTask,
	opts classification.EngineOptions,
	assignments []classification.TagAssignment,
	aiTitle, aiSummary, sourceLang, transTitle, transSummary, transTarget, runModel string,
	runErr error,
) {
	if runErr != nil {
		slog.Warn("Classification task failed", "task_id", task.ID, "module_id", task.ModuleID, "provider", opts.Provider, "error", runErr)
		_ = s.clsRepo.FailTask(task.ID, opts.Provider, runModel, runErr.Error())
		return
	}

	if s.scraperRepo != nil && (aiTitle != "" || aiSummary != "" || sourceLang != "" || transTitle != "" || transSummary != "") {
		if transTarget == "" {
			transTarget = opts.TranslateTarget
		}
		_ = s.scraperRepo.SaveAIEnrichment(task.ResultID, aiTitle, aiSummary, sourceLang, transTitle, transSummary, transTarget)
	}

	if len(assignments) == 0 {
		errMsg := "no tags assigned (confidence threshold not met)"
		slog.Warn("Classification task yielded zero tags", "task_id", task.ID, "module_id", task.ModuleID, "provider", opts.Provider, "model", runModel)
		_ = s.clsRepo.FailTask(task.ID, opts.Provider, runModel, errMsg)
		return
	}

	if err := s.clsRepo.ReplaceResultTags(task.ResultID, assignments, true); err != nil {
		_ = s.clsRepo.FailTask(task.ID, opts.Provider, runModel, err.Error())
		return
	}

	_ = s.clsRepo.CompleteTask(task.ID, opts.Provider, runModel, len(assignments))
}

func (s *ClassificationService) resolveEffectiveOptions(moduleID string) (classification.EngineOptions, error) {
	sysMap, err := s.cfgRepo.GetMap()
	if err != nil {
		return classification.EngineOptions{}, err
	}

	conf, _ := strconv.Atoi(sysMap["classification_confidence"])
	if conf <= 0 {
		conf = 60
	}
	maxInputChars := classification.DefaultMaxInputChars
	if rawLimit, exists := sysMap["classification_max_input_chars"]; exists && strings.TrimSpace(rawLimit) != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(rawLimit)); err == nil && parsed >= 0 {
			maxInputChars = parsed
		}
	}
	truncateStrategy := classification.NormalizeTruncateStrategy(sysMap["classification_truncate_strategy"])

	opts := classification.EngineOptions{
		Provider:               strings.ToLower(strings.TrimSpace(sysMap["classification_provider"])),
		ModelName:              strings.TrimSpace(sysMap["classification_onnx_model"]),
		Confidence:             conf,
		MaxInputChars:          maxInputChars,
		TruncateStrategy:       truncateStrategy,
		LLMProtocol:            strings.ToLower(strings.TrimSpace(sysMap["classification_llm_protocol"])),
		LLMURL:                 strings.TrimSpace(sysMap["classification_llm_url"]),
		LLMAPIKey:              strings.TrimSpace(sysMap["classification_llm_api_key"]),
		LLMModel:               strings.TrimSpace(sysMap["classification_llm_model"]),
		LLMPrompt:              strings.TrimSpace(sysMap["classification_llm_prompt"]),
		TranslateEnabled:       strings.EqualFold(strings.TrimSpace(sysMap["classification_translate_enabled"]), "true"),
		TranslateTarget:        strings.TrimSpace(sysMap["classification_translate_target"]),
		TranslateTitleMaxLen:   parsePositiveInt(sysMap["classification_translate_title_max_len"], 25),
		TranslateSummaryMaxLen: parsePositiveInt(sysMap["classification_translate_summary_max_len"], 120),
	}
	if opts.TranslateTarget == "" {
		opts.TranslateTarget = "zh_CN"
	}
	if opts.Provider == "" {
		opts.Provider = "none"
	}
	if opts.LLMProtocol == "" {
		opts.LLMProtocol = "ollama"
	}
	if opts.LLMURL == "" {
		opts.LLMURL = "http://127.0.0.1:11434"
	}

	var profile *model.TagProfile
	if moduleID != "" {
		modCfg, err := s.clsRepo.GetModuleConfig(moduleID)
		if err == nil && modCfg != nil && modCfg.OverrideSystem {
			modProv := strings.ToLower(strings.TrimSpace(modCfg.Provider))
			if modProv != "" && modProv != "system" {
				opts.Provider = modProv
			}
			if strings.TrimSpace(modCfg.ModelName) != "" {
				opts.ModelName = strings.TrimSpace(modCfg.ModelName)
			}
			if modCfg.ProfileID != nil && *modCfg.ProfileID > 0 {
				if p, pErr := s.clsRepo.GetProfile(*modCfg.ProfileID); pErr == nil {
					profile = p
				}
			}
		}
	}

	if profile == nil {
		if p, pErr := s.clsRepo.GetDefaultProfile(); pErr == nil {
			profile = p
		}
	}
	opts.Profile = repository.ProfileToSpec(profile)
	return opts, nil
}

func (s *ClassificationService) EnqueueSavedResults(records []model.ScraperResult) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	pairs := make([]struct {
		ResultID uint
		ModuleID string
	}, 0, len(records))
	for _, r := range records {
		pairs = append(pairs, struct {
			ResultID uint
			ModuleID string
		}{ResultID: r.ID, ModuleID: r.ModuleID})
	}
	added, err := s.clsRepo.EnqueueResults(pairs)
	if err == nil && added > 0 {
		s.Wake()
	}
	return added, err
}

func (s *ClassificationService) EnqueueUntagged(limit int) (int, error) {
	items, err := s.clsRepo.ListUntaggedResults(limit)
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	added, err := s.clsRepo.EnqueueResults(items)
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if added > 0 {
		s.Wake()
	}
	return added, nil
}

func (s *ClassificationService) EnqueueBatch(pairs []struct {
	ResultID uint
	ModuleID string
}) (int, error) {
	added, err := s.clsRepo.EnqueueResults(pairs)
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if added > 0 {
		s.Wake()
	}
	return added, nil
}

func (s *ClassificationService) GetOverview() (*ClassificationOverviewView, error) {
	sysMap, _ := s.cfgRepo.GetMap()
	provider := strings.TrimSpace(sysMap["classification_provider"])
	if provider == "" {
		provider = "none"
	}
	conf, _ := strconv.Atoi(sysMap["classification_confidence"])
	if conf <= 0 {
		conf = 60
	}
	localModels, _ := s.onnxMgr.ListLocalModels()
	stats, _ := s.clsRepo.GetQueueStats()
	state, curID := s.WorkerState()

	llmModels, _ := s.clsRepo.ListLLMProfiles()
	maskedLLMModels := make([]model.LLMModelProfile, 0, len(llmModels))
	for _, m := range llmModels {
		maskedLLMModels = append(maskedLLMModels, maskLLMProfileSecret(m))
	}

	return &ClassificationOverviewView{
		SystemProvider:   provider,
		SystemConfidence: conf,
		ONNXEnv:          s.onnxMgr.EnvStatus(),
		ONNXPresetGroups: s.onnxMgr.Presets(),
		ONNXLocalModels:  localModels,
		LLMPresetModels:  classification.PresetLLMModels(),
		LLMModels:        maskedLLMModels,
		Queue: QueueStatusView{
			WorkerState:   state,
			Paused:        s.paused.Load(),
			CurrentTaskID: curID,
			Stats:         stats,
		},
		Jobs: s.ListJobs(),
	}, nil
}

func cloneJobCopy(j ClassificationJob) ClassificationJob {
	if j.FinishedAt != nil {
		t := *j.FinishedAt
		j.FinishedAt = &t
	}
	return j
}

func (s *ClassificationService) ListJobs() []ClassificationJob {
	s.jobsMu.RLock()
	defer s.jobsMu.RUnlock()
	if len(s.jobOrder) == 0 {
		return []ClassificationJob{}
	}
	out := make([]ClassificationJob, 0, len(s.jobOrder))
	for i := len(s.jobOrder) - 1; i >= 0; i-- {
		if entry, ok := s.jobs[s.jobOrder[i]]; ok {
			out = append(out, cloneJobCopy(entry.job))
		}
	}
	return out
}

func (s *ClassificationService) GetJob(id string) (*ClassificationJob, error) {
	s.jobsMu.RLock()
	defer s.jobsMu.RUnlock()
	entry, ok := s.jobs[id]
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	cp := cloneJobCopy(entry.job)
	return &cp, nil
}

func (s *ClassificationService) CancelJob(id string) (*ClassificationJob, error) {
	s.jobsMu.Lock()
	entry, ok := s.jobs[id]
	if !ok {
		s.jobsMu.Unlock()
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	var cancelFn context.CancelFunc
	if entry.job.Status == ClassJobRunning {
		now := time.Now().UTC()
		entry.job.Status = ClassJobCancelled
		entry.job.Stage = "cancelled"
		entry.job.Indeterminate = false
		entry.job.UpdatedAt = now
		entry.job.FinishedAt = &now
		cancelFn = entry.cancel
	}
	cp := cloneJobCopy(entry.job)
	s.jobsMu.Unlock()

	if cancelFn != nil {
		cancelFn()
	}
	return &cp, nil
}

func (s *ClassificationService) DismissJob(id string) error {
	s.jobsMu.Lock()
	defer s.jobsMu.Unlock()
	entry, ok := s.jobs[id]
	if !ok {
		return nil
	}
	if entry.job.Status == ClassJobRunning {
		return common.NewAPIError(http.StatusConflict, common.ErrOperationFailed)
	}
	delete(s.jobs, id)
	nextOrder := make([]string, 0, len(s.jobOrder))
	for _, jid := range s.jobOrder {
		if jid != id {
			nextOrder = append(nextOrder, jid)
		}
	}
	s.jobOrder = nextOrder
	return nil
}

func (s *ClassificationService) launchAsyncJob(
	kind, target, endpointURL, initialStage, initialMsg string,
	run func(ctx context.Context, onProgress func(classification.ProgressUpdate)) (output string, err error),
) ClassificationJob {
	s.jobsMu.Lock()
	if s.jobs == nil {
		s.jobs = make(map[string]*classJobEntry)
	}
	for _, id := range s.jobOrder {
		if existing, ok := s.jobs[id]; ok {
			if existing.job.Kind == kind && existing.job.Target == target && existing.job.Status == ClassJobRunning {
				cp := cloneJobCopy(existing.job)
				s.jobsMu.Unlock()
				return cp
			}
		}
	}

	seq := s.jobSeq.Add(1)
	jobID := fmt.Sprintf("cls_%d_%d", time.Now().UTC().UnixMilli(), seq)
	baseCtx := s.bgCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(baseCtx)
	now := time.Now().UTC()

	entry := &classJobEntry{
		job: ClassificationJob{
			ID:            jobID,
			Kind:          kind,
			Target:        target,
			EndpointURL:   endpointURL,
			Status:        ClassJobRunning,
			Stage:         initialStage,
			Message:       initialMsg,
			CurrentItem:   target,
			Percent:       -1,
			Indeterminate: true,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		cancel: cancel,
	}
	s.jobs[jobID] = entry
	s.jobOrder = append(s.jobOrder, jobID)
	s.pruneJobsLocked(now)
	cp := cloneJobCopy(entry.job)
	s.jobsWG.Add(1)
	s.jobsMu.Unlock()

	go func() {
		defer s.jobsWG.Done()
		defer cancel()

		onProgress := func(upd classification.ProgressUpdate) {
			s.jobsMu.Lock()
			defer s.jobsMu.Unlock()
			e, ok := s.jobs[jobID]
			if !ok || e.job.Status != ClassJobRunning {
				return
			}
			ts := time.Now().UTC()
			if upd.Stage != "" {
				e.job.Stage = upd.Stage
			}
			if upd.Message != "" {
				e.job.Message = upd.Message
			}
			if upd.CurrentItem != "" {
				e.job.CurrentItem = upd.CurrentItem
			}
			if upd.CompletedBytes > 0 || upd.TotalBytes > 0 {
				e.job.CompletedBytes = upd.CompletedBytes
				e.job.TotalBytes = upd.TotalBytes
			}
			e.job.Percent = upd.Percent
			e.job.Indeterminate = upd.Indeterminate
			e.job.UpdatedAt = ts
		}

		out, runErr := run(ctx, onProgress)

		s.jobsMu.Lock()
		defer s.jobsMu.Unlock()
		e, ok := s.jobs[jobID]
		if !ok {
			return
		}
		if e.job.Status == ClassJobCancelled {
			return
		}
		doneAt := time.Now().UTC()
		e.job.UpdatedAt = doneAt
		e.job.FinishedAt = &doneAt
		e.job.Output = strings.TrimSpace(out)
		e.job.Indeterminate = false
		if runErr != nil {
			if errors.Is(runErr, context.Canceled) && ctx.Err() != nil {
				e.job.Status = ClassJobCancelled
				e.job.Stage = "cancelled"
			} else {
				e.job.Status = ClassJobFailed
				e.job.Stage = "failed"
				e.job.Error = runErr.Error()
			}
			return
		}
		e.job.Status = ClassJobCompleted
		e.job.Stage = "ready"
		e.job.Percent = 100
		if e.job.TotalBytes > 0 && e.job.CompletedBytes < e.job.TotalBytes {
			e.job.CompletedBytes = e.job.TotalBytes
		}
	}()

	return cp
}

func (s *ClassificationService) pruneJobsLocked(now time.Time) {
	if len(s.jobOrder) <= 20 {
		return
	}
	kept := make([]string, 0, len(s.jobOrder))
	finishedToDrop := len(s.jobOrder) - 20
	for _, id := range s.jobOrder {
		entry, ok := s.jobs[id]
		if !ok {
			continue
		}
		if entry.job.Status != ClassJobRunning && (finishedToDrop > 0 || (entry.job.FinishedAt != nil && now.Sub(*entry.job.FinishedAt) > 2*time.Hour)) {
			delete(s.jobs, id)
			if finishedToDrop > 0 {
				finishedToDrop--
			}
			continue
		}
		kept = append(kept, id)
	}
	s.jobOrder = kept
}

func (s *ClassificationService) StartPrepareONNXEnvJob() ClassificationJob {
	return s.launchAsyncJob(
		ClassJobONNXEnv,
		"onnx_runtime",
		"",
		"preparing_env",
		"initializing python runtime",
		func(ctx context.Context, onProgress func(classification.ProgressUpdate)) (string, error) {
			out, err := s.onnxMgr.PrepareEnvWithProgress(s.resolveGlobalProxyCtx(ctx), onProgress)
			if err == nil && s.bus != nil {
				s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.onnx_env_ready", nil, nil, "classification", "onnx")
			}
			return out, err
		},
	)
}

func (s *ClassificationService) PrepareONNXEnv(ctx context.Context) (classification.ONNXEnvStatus, string, error) {
	out, err := s.onnxMgr.PrepareEnvWithProgress(s.resolveGlobalProxyCtx(ctx), nil)
	if err != nil {
		return s.onnxMgr.EnvStatus(), out, common.NewAPIError(http.StatusInternalServerError, common.ErrONNXEnvFailed, map[string]any{"detail": err.Error()})
	}
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.onnx_env_ready", nil, nil, "classification", "onnx")
	}
	return s.onnxMgr.EnvStatus(), out, nil
}

func (s *ClassificationService) StartDownloadONNXModelJob(repoID string) (ClassificationJob, error) {
	clean := strings.TrimSpace(repoID)
	if clean == "" || !strings.Contains(clean, "/") || strings.Contains(clean, "..") {
		return ClassificationJob{}, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	job := s.launchAsyncJob(
		ClassJobONNXDownload,
		clean,
		"",
		"resolving",
		"queued",
		func(ctx context.Context, onProgress func(classification.ProgressUpdate)) (string, error) {
			if err := s.onnxMgr.DownloadModelWithProgress(s.resolveGlobalProxyCtx(ctx), clean, onProgress); err != nil {
				return "", err
			}
			if s.bus != nil {
				s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.model_downloaded", map[string]any{"model": clean}, nil, "classification", "onnx")
			}
			return "", nil
		},
	)
	return job, nil
}

func (s *ClassificationService) DownloadONNXModel(ctx context.Context, repoID string) error {
	if err := s.onnxMgr.DownloadModelWithProgress(s.resolveGlobalProxyCtx(ctx), repoID, nil); err != nil {
		return common.NewAPIError(http.StatusBadGateway, common.ErrModelDownloadFailed, map[string]any{"detail": err.Error()})
	}
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.model_downloaded", map[string]any{"model": repoID}, nil, "classification", "onnx")
	}
	return nil
}

func (s *ClassificationService) DeleteONNXModel(name string) error {
	if err := s.onnxMgr.DeleteModel(name); err != nil {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	return nil
}

func (s *ClassificationService) ListOllamaModels(ctx context.Context, urlOverride string) ([]classification.OllamaModelInfo, error) {
	baseURL := strings.TrimSpace(urlOverride)
	if baseURL == "" {
		sysMap, _ := s.cfgRepo.GetMap()
		baseURL = strings.TrimSpace(sysMap["classification_llm_url"])
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	list, err := s.llmCls.ListOllamaModels(s.resolveGlobalProxyCtx(ctx), baseURL)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOllamaRequestFailed, map[string]any{"detail": err.Error()})
	}
	return list, nil
}

func (s *ClassificationService) StartPullOllamaModelJob(urlOverride, modelName string) (ClassificationJob, error) {
	cleanModel := strings.TrimSpace(modelName)
	if cleanModel == "" {
		return ClassificationJob{}, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	baseURL := strings.TrimSpace(urlOverride)
	if baseURL == "" {
		sysMap, _ := s.cfgRepo.GetMap()
		baseURL = strings.TrimSpace(sysMap["classification_llm_url"])
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	job := s.launchAsyncJob(
		ClassJobOllamaPull,
		cleanModel,
		baseURL,
		"resolving",
		"pulling manifest",
		func(ctx context.Context, onProgress func(classification.ProgressUpdate)) (string, error) {
			if err := s.llmCls.PullOllamaModel(s.resolveGlobalProxyCtx(ctx), baseURL, cleanModel, onProgress); err != nil {
				return "", err
			}
			if s.bus != nil {
				s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.model_downloaded", map[string]any{"model": cleanModel}, nil, "classification", "ollama")
			}
			return "", nil
		},
	)
	return job, nil
}

func (s *ClassificationService) PullOllamaModel(ctx context.Context, urlOverride, modelName string) error {
	baseURL := strings.TrimSpace(urlOverride)
	if baseURL == "" {
		sysMap, _ := s.cfgRepo.GetMap()
		baseURL = strings.TrimSpace(sysMap["classification_llm_url"])
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	if err := s.llmCls.PullOllamaModel(s.resolveGlobalProxyCtx(ctx), baseURL, modelName, nil); err != nil {
		return common.NewAPIError(http.StatusBadGateway, common.ErrOllamaRequestFailed, map[string]any{"detail": err.Error()})
	}
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.classification.model_downloaded", map[string]any{"model": modelName}, nil, "classification", "ollama")
	}
	return nil
}

func (s *ClassificationService) ListProfiles() ([]model.TagProfile, error) {
	list, err := s.clsRepo.ListProfiles()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return list, nil
}

func (s *ClassificationService) CreateProfile(input repository.ProfileSaveInput) (*model.TagProfile, error) {
	p, err := s.clsRepo.CreateProfile(input)
	if err != nil {
		return nil, common.SanitizeDBError(err)
	}
	return p, nil
}

func (s *ClassificationService) UpdateProfile(id uint, input repository.ProfileSaveInput) (*model.TagProfile, error) {
	p, err := s.clsRepo.UpdateProfile(id, input)
	if err != nil {
		return nil, common.SanitizeDBError(err)
	}
	return p, nil
}

func (s *ClassificationService) DeleteProfile(id uint) error {
	if err := s.clsRepo.DeleteProfile(id); err != nil {
		return common.NewAPIError(http.StatusBadRequest, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	return nil
}

func (s *ClassificationService) LoadDefaultProfileTemplate(id uint, locale string) (*model.TagProfile, error) {
	existing, err := s.clsRepo.GetProfile(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrClassificationProfileNotFound)
	}
	if strings.TrimSpace(locale) == "" && s.cfgRepo != nil {
		if sysMap, cfgErr := s.cfgRepo.GetMap(); cfgErr == nil {
			locale = sysMap["default_locale"]
		}
	}
	tpl := classification.DefaultTemplate(locale)
	groups := make([]repository.ProfileGroupInput, 0, len(tpl.Groups))
	for _, g := range tpl.Groups {
		tags := make([]repository.ProfileTagInput, 0, len(g.Tags))
		for _, t := range g.Tags {
			tags = append(tags, repository.ProfileTagInput{
				Name:        t.Name,
				Description: t.Description,
				Priority:    t.Priority,
				Keywords:    t.Keywords,
			})
		}
		groups = append(groups, repository.ProfileGroupInput{
			Name:          g.Name,
			Description:   g.Description,
			SelectionMode: g.SelectionMode,
			MaxResults:    g.MaxResults,
			Tags:          tags,
		})
	}
	targetName := strings.TrimSpace(tpl.Name)
	if targetName == "" {
		targetName = existing.Name
	}
	targetDesc := strings.TrimSpace(tpl.Description)
	if targetDesc == "" {
		targetDesc = existing.Description
	}
	updated, err := s.clsRepo.UpdateProfile(id, repository.ProfileSaveInput{
		Name:        targetName,
		Description: targetDesc,
		IsDefault:   existing.IsDefault,
		Groups:      groups,
	})
	if err != nil {
		// Retry preserving existing name in case another profile already uses tpl.Name.
		updated, err = s.clsRepo.UpdateProfile(id, repository.ProfileSaveInput{
			Name:        existing.Name,
			Description: targetDesc,
			IsDefault:   existing.IsDefault,
			Groups:      groups,
		})
	}
	if err != nil {
		return nil, common.SanitizeDBError(err)
	}
	return updated, nil
}

// ApplyDefaultProfileForLocale populates the system default tag profile using the
// template matching the specified locale code.
func (s *ClassificationService) ApplyDefaultProfileForLocale(locale string) error {
	defProf, err := s.clsRepo.GetDefaultProfile()
	if err != nil || defProf == nil {
		return err
	}
	tpl := classification.DefaultTemplate(locale)
	groups := make([]repository.ProfileGroupInput, 0, len(tpl.Groups))
	for _, g := range tpl.Groups {
		tags := make([]repository.ProfileTagInput, 0, len(g.Tags))
		for _, t := range g.Tags {
			tags = append(tags, repository.ProfileTagInput{
				Name:        t.Name,
				Description: t.Description,
				Priority:    t.Priority,
				Keywords:    t.Keywords,
			})
		}
		groups = append(groups, repository.ProfileGroupInput{
			Name:          g.Name,
			Description:   g.Description,
			SelectionMode: g.SelectionMode,
			MaxResults:    g.MaxResults,
			Tags:          tags,
		})
	}
	name := tpl.Name
	if strings.TrimSpace(name) == "" {
		name = defProf.Name
	}
	desc := tpl.Description
	if strings.TrimSpace(desc) == "" {
		desc = defProf.Description
	}
	_, err = s.clsRepo.UpdateProfile(defProf.ID, repository.ProfileSaveInput{
		Name:        name,
		Description: desc,
		IsDefault:   true,
		Groups:      groups,
	})
	return err
}

func resolveModuleLocaleText(fallback string, i18nMap map[string]string, locale string) string {
	loc := strings.TrimSpace(locale)
	if len(i18nMap) > 0 {
		if loc != "" {
			if v := strings.TrimSpace(i18nMap[loc]); v != "" {
				return v
			}
			langPrefix := strings.ToLower(strings.SplitN(strings.ReplaceAll(loc, "-", "_"), "_", 2)[0])
			for k, v := range i18nMap {
				kPrefix := strings.ToLower(strings.SplitN(strings.ReplaceAll(k, "-", "_"), "_", 2)[0])
				if kPrefix == langPrefix && strings.TrimSpace(v) != "" {
					return strings.TrimSpace(v)
				}
			}
		}
		if v := strings.TrimSpace(i18nMap["en_US"]); v != "" && strings.TrimSpace(fallback) == "" {
			return v
		}
	}
	return strings.TrimSpace(fallback)
}

func resolveModuleLocaleSlice(fallback []string, i18nMap map[string][]string, locale string) []string {
	loc := strings.TrimSpace(locale)
	if len(i18nMap) > 0 && loc != "" {
		if len(i18nMap[loc]) > 0 {
			return i18nMap[loc]
		}
		langPrefix := strings.ToLower(strings.SplitN(strings.ReplaceAll(loc, "-", "_"), "_", 2)[0])
		for k, v := range i18nMap {
			kPrefix := strings.ToLower(strings.SplitN(strings.ReplaceAll(k, "-", "_"), "_", 2)[0])
			if kPrefix == langPrefix && len(v) > 0 {
				return v
			}
		}
	}
	return fallback
}

// SyncModuleTaxonomyProfile registers or updates a plugin-provided classification taxonomy profile
// and binds it as the module's initial override strategy if no module config exists yet.
func (s *ClassificationService) SyncModuleTaxonomyProfile(moduleID, moduleVersion, locale string, spec *module.TaxonomySpec) error {
	moduleID = strings.TrimSpace(moduleID)
	if moduleID == "" || spec == nil || len(spec.Groups) == 0 || s.clsRepo == nil {
		return nil
	}
	if strings.TrimSpace(moduleVersion) == "" {
		moduleVersion = module.DefaultVersion
	}

	name := resolveModuleLocaleText(spec.Name, spec.NameI18n, locale)
	if name == "" {
		name = moduleID
	}
	desc := resolveModuleLocaleText(spec.Description, spec.DescI18n, locale)

	groups := make([]repository.ProfileGroupInput, 0, len(spec.Groups))
	for _, g := range spec.Groups {
		gName := resolveModuleLocaleText(g.Name, g.NameI18n, locale)
		if gName == "" {
			continue
		}
		tags := make([]repository.ProfileTagInput, 0, len(g.Tags))
		for _, t := range g.Tags {
			tName := resolveModuleLocaleText(t.Name, t.NameI18n, locale)
			if tName == "" {
				continue
			}
			tags = append(tags, repository.ProfileTagInput{
				Name:        tName,
				Description: resolveModuleLocaleText(t.Description, t.DescI18n, locale),
				Priority:    t.Priority,
				Keywords:    resolveModuleLocaleSlice(t.Keywords, t.KeywordsI18n, locale),
			})
		}
		if len(tags) == 0 {
			continue
		}
		groups = append(groups, repository.ProfileGroupInput{
			Name:          gName,
			Description:   resolveModuleLocaleText(g.Description, g.DescI18n, locale),
			SelectionMode: g.SelectionMode,
			MaxResults:    g.MaxResults,
			Tags:          tags,
		})
	}
	if len(groups) == 0 {
		return nil
	}

	saveIn := repository.ProfileSaveInput{
		Name:           name,
		Description:    desc,
		IsDefault:      false,
		SourceModuleID: moduleID,
		SourceVersion:  moduleVersion,
		Groups:         groups,
	}

	existing, err := s.clsRepo.GetProfileBySourceModule(moduleID)
	if err == nil && existing != nil {
		targetProfID := existing.ID
		if strings.TrimSpace(existing.SourceVersion) != strings.TrimSpace(moduleVersion) {
			if updated, upErr := s.clsRepo.UpdateProfile(existing.ID, saveIn); upErr == nil && updated != nil {
				targetProfID = updated.ID
			}
		}
		if !s.clsRepo.HasModuleConfigRecord(moduleID) {
			_ = s.clsRepo.UpsertModuleConfig(&model.ModuleClassificationConfig{
				ModuleID:       moduleID,
				OverrideSystem: true,
				Provider:       "system",
				Confidence:     60,
				ProfileID:      &targetProfID,
			})
		}
		return nil
	}

	created, createErr := s.clsRepo.CreateProfile(saveIn)
	if createErr != nil {
		// Retry with module ID suffix in case a user profile already uses the same display name.
		saveIn.Name = fmt.Sprintf("%s [%s]", name, moduleID)
		created, createErr = s.clsRepo.CreateProfile(saveIn)
		if createErr != nil {
			return createErr
		}
	}
	if created != nil && !s.clsRepo.HasModuleConfigRecord(moduleID) {
		pid := created.ID
		_ = s.clsRepo.UpsertModuleConfig(&model.ModuleClassificationConfig{
			ModuleID:       moduleID,
			OverrideSystem: true,
			Provider:       "system",
			Confidence:     60,
			ProfileID:      &pid,
		})
	}
	return nil
}

func (s *ClassificationService) GetModuleConfig(moduleID string) (*ModuleClassificationConfigView, error) {
	if _, err := s.modRepo.GetByID(moduleID); err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	cfg, err := s.clsRepo.GetModuleConfig(moduleID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	keyView := ""
	if cfg.LLMAPIKey != "" {
		keyView = "********"
	}
	return &ModuleClassificationConfigView{
		ModuleID:         cfg.ModuleID,
		OverrideSystem:   cfg.OverrideSystem,
		Provider:         cfg.Provider,
		ModelName:        cfg.ModelName,
		Confidence:       cfg.Confidence,
		MaxInputChars:    cfg.MaxInputChars,
		TruncateStrategy: cfg.TruncateStrategy,
		ProfileID:        cfg.ProfileID,
		LLMProfileID:     cfg.LLMProfileID,
		LLMProtocol:      cfg.LLMProtocol,
		LLMURL:           cfg.LLMURL,
		LLMAPIKey:        keyView,
		LLMModel:         cfg.LLMModel,
		LLMPrompt:        cfg.LLMPrompt,
	}, nil
}

func (s *ClassificationService) SaveModuleConfig(moduleID string, in ModuleClassificationConfigView) error {
	if _, err := s.modRepo.GetByID(moduleID); err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	existing, _ := s.clsRepo.GetModuleConfig(moduleID)
	apiKey := strings.TrimSpace(in.LLMAPIKey)
	if apiKey == "********" && existing != nil {
		apiKey = existing.LLMAPIKey
	}
	conf := in.Confidence
	if conf <= 0 {
		conf = 60
	}
	if conf > 100 {
		conf = 100
	}
	prov := strings.ToLower(strings.TrimSpace(in.Provider))
	if prov != "system" && prov != "none" && prov != "onnx" && prov != "llm" {
		prov = "system"
	}
	proto := strings.ToLower(strings.TrimSpace(in.LLMProtocol))
	if proto != "ollama" && proto != "openai" {
		proto = "ollama"
	}
	var maxChars *int
	if in.MaxInputChars != nil && *in.MaxInputChars >= 0 {
		v := *in.MaxInputChars
		maxChars = &v
	}
	truncStrategy := strings.ToLower(strings.TrimSpace(in.TruncateStrategy))
	if truncStrategy != classification.TruncateStrategyTitleHeadTail &&
		truncStrategy != classification.TruncateStrategyHead &&
		truncStrategy != classification.TruncateStrategyTail {
		truncStrategy = ""
	}
	var llmProfileID *uint
	if in.LLMProfileID != nil && *in.LLMProfileID > 0 {
		idCopy := *in.LLMProfileID
		llmProfileID = &idCopy
	}
	rec := &model.ModuleClassificationConfig{
		ModuleID:         moduleID,
		OverrideSystem:   in.OverrideSystem,
		Provider:         prov,
		ModelName:        strings.TrimSpace(in.ModelName),
		Confidence:       conf,
		MaxInputChars:    maxChars,
		TruncateStrategy: truncStrategy,
		ProfileID:        in.ProfileID,
		LLMProfileID:     llmProfileID,
		LLMProtocol:      proto,
		LLMURL:           strings.TrimSpace(in.LLMURL),
		LLMAPIKey:        apiKey,
		LLMModel:         strings.TrimSpace(in.LLMModel),
		LLMPrompt:        strings.TrimSpace(in.LLMPrompt),
	}
	if err := s.clsRepo.UpsertModuleConfig(rec); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ClassificationService) GetQueueStatus() (QueueStatusView, error) {
	stats, err := s.clsRepo.GetQueueStats()
	if err != nil {
		return QueueStatusView{}, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	state, curID := s.WorkerState()
	return QueueStatusView{
		WorkerState:   state,
		Paused:        s.paused.Load(),
		CurrentTaskID: curID,
		Stats:         stats,
		ModuleOptions: s.listScraperModuleOptions(),
	}, nil
}

func (s *ClassificationService) listScraperModuleOptions() []ModuleOptionDTO {
	if s.modRepo == nil {
		return nil
	}
	mods, err := s.modRepo.ListByKind(model.ModuleKindScraper)
	if err != nil {
		return nil
	}
	out := make([]ModuleOptionDTO, 0, len(mods))
	for _, m := range mods {
		out = append(out, ModuleOptionDTO{
			ID:      m.ID,
			NameKey: m.NameKey,
			Kind:    m.Kind,
		})
	}
	return out
}

func (s *ClassificationService) ListQueueTasks(status string, page, pageSize int) ([]repository.ClassificationTaskView, int64, error) {
	items, total, err := s.clsRepo.ListTasks(status, page, pageSize)
	if err != nil {
		return nil, 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.modRepo != nil && len(items) > 0 {
		if mods, mErr := s.modRepo.ListByKind(model.ModuleKindScraper); mErr == nil {
			nameMap := make(map[string]string, len(mods))
			for _, m := range mods {
				nameMap[m.ID] = m.NameKey
			}
			for i := range items {
				if nk := nameMap[items[i].ModuleID]; nk != "" {
					items[i].ModuleNameKey = nk
				}
			}
		}
	}
	return items, total, nil
}

func (s *ClassificationService) GetQueueTaskDetail(taskID uint) (*repository.ClassificationTaskDetailView, error) {
	detail, err := s.clsRepo.GetTaskDetail(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
		}
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return detail, nil
}

func (s *ClassificationService) CancelPendingTasks() (int64, error) {
	cnt, err := s.clsRepo.CancelPending()
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return cnt, nil
}

func (s *ClassificationService) CancelTask(taskID uint) error {
	if err := s.clsRepo.CancelTask(taskID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ClassificationService) RetryTask(taskID uint) error {
	if err := s.clsRepo.RetryTask(taskID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	s.Wake()
	return nil
}

func (s *ClassificationService) RetryFailedTasks() (int64, error) {
	cnt, err := s.clsRepo.RetryFailed()
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if cnt > 0 {
		s.Wake()
	}
	return cnt, nil
}

func (s *ClassificationService) ClearFinishedTasks() (int64, error) {
	cnt, err := s.clsRepo.ClearFinished()
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return cnt, nil
}

func (s *ClassificationService) ListAllTags() ([]model.Tag, error) {
	tags, err := s.clsRepo.ListAllTags()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return tags, nil
}

func (s *ClassificationService) isModuleLLMOverride(moduleID string) bool {
	if strings.TrimSpace(moduleID) == "" {
		return false
	}
	modCfg, err := s.clsRepo.GetModuleConfig(moduleID)
	if err != nil || modCfg == nil || !modCfg.OverrideSystem {
		return false
	}
	return modCfg.LLMProfileID != nil && *modCfg.LLMProfileID > 0
}

func (s *ClassificationService) resolveLLMModelCandidates(moduleID string) []model.LLMModelProfile {
	if strings.TrimSpace(moduleID) != "" {
		modCfg, err := s.clsRepo.GetModuleConfig(moduleID)
		if err == nil && modCfg != nil && modCfg.OverrideSystem && modCfg.LLMProfileID != nil && *modCfg.LLMProfileID > 0 {
			if p, pErr := s.clsRepo.GetLLMProfile(*modCfg.LLMProfileID); pErr == nil && p != nil && p.ID > 0 {
				return []model.LLMModelProfile{*p}
			}
		}
	}
	if list, err := s.clsRepo.ListEnabledLLMProfiles(); err == nil {
		return list
	}
	return nil
}

func applyLLMProfileToOptions(baseOpts classification.EngineOptions, prof model.LLMModelProfile) classification.EngineOptions {
	runOpts := baseOpts
	if p := strings.ToLower(strings.TrimSpace(prof.Protocol)); p != "" {
		runOpts.LLMProtocol = p
	}
	runOpts.LLMURL = strings.TrimSpace(prof.BaseURL)
	if runOpts.LLMURL == "" {
		runOpts.LLMURL = classification.DefaultProtocolBaseURL(runOpts.LLMProtocol)
	}
	runOpts.LLMAPIKey = strings.TrimSpace(prof.APIKey)
	runOpts.LLMModel = strings.TrimSpace(prof.ModelName)
	if prof.Confidence > 0 {
		runOpts.Confidence = prof.Confidence
	}
	if prof.MaxInputChars >= 0 {
		runOpts.MaxInputChars = prof.MaxInputChars
	}
	if strings.TrimSpace(prof.TruncateStrategy) != "" {
		runOpts.TruncateStrategy = classification.NormalizeTruncateStrategy(prof.TruncateStrategy)
	}
	runOpts.LLMPrompt = strings.TrimSpace(prof.CustomPrompt)
	runOpts.TranslateEnabled = prof.TranslateEnabled
	if strings.TrimSpace(prof.TranslateTarget) != "" {
		runOpts.TranslateTarget = strings.TrimSpace(prof.TranslateTarget)
	}
	if prof.TranslateTitleMaxLen > 0 {
		runOpts.TranslateTitleMaxLen = prof.TranslateTitleMaxLen
	}
	if prof.TranslateSummaryMaxLen > 0 {
		runOpts.TranslateSummaryMaxLen = prof.TranslateSummaryMaxLen
	}
	return runOpts
}

func (s *ClassificationService) recordAttempt(
	taskID uint,
	attemptNo int,
	provider, protocol, modelName string,
	prof *model.LLMModelProfile,
	status string,
	durationMS int64,
	errMsg string,
	startedAt, finishedAt time.Time,
) {
	if s.clsRepo == nil || taskID == 0 {
		return
	}
	var profID *uint
	var profName string
	if prof != nil {
		if prof.ID > 0 {
			idCopy := prof.ID
			profID = &idCopy
		}
		profName = prof.DisplayName
	}
	_ = s.clsRepo.CreateTaskAttempt(&model.ClassificationTaskAttempt{
		TaskID:       taskID,
		AttemptNo:    attemptNo,
		Provider:     provider,
		Protocol:     protocol,
		ModelName:    modelName,
		ProfileID:    profID,
		ProfileName:  profName,
		Status:       status,
		DurationMS:   durationMS,
		ErrorMessage: errMsg,
		StartedAt:    startedAt,
		FinishedAt:   &finishedAt,
	})
}

func (s *ClassificationService) emitLLMFallbackEvent(taskID uint, moduleID, fromModel, toModel, reason string) {
	if s.bus == nil {
		return
	}
	s.bus.Emit(model.EventLevelWarning, model.EventCategoryTask, "event.classification.llm_fallback", map[string]any{
		"task_id":    taskID,
		"from_model": fromModel,
		"to_model":   toModel,
	}, map[string]any{
		"module_id": moduleID,
		"reason":    reason,
	}, "classification", moduleID)
}

func (s *ClassificationService) classifyWithLLMFallback(
	ctx context.Context,
	taskID uint,
	moduleID string,
	item classification.InputItem,
	baseOpts classification.EngineOptions,
) (classification.ClassificationOutput, string, string, error) {
	candidates := s.resolveLLMModelCandidates(moduleID)
	if len(candidates) == 0 {
		return classification.ClassificationOutput{}, "", baseOpts.TranslateTarget, errors.New("no enabled LLM model profile configured")
	}
	return s.classifyWithLLMFallbackCandidates(ctx, taskID, moduleID, item, baseOpts, candidates, 0)
}

func (s *ClassificationService) classifyWithLLMFallbackCandidates(
	ctx context.Context,
	taskID uint,
	moduleID string,
	item classification.InputItem,
	baseOpts classification.EngineOptions,
	candidates []model.LLMModelProfile,
	startAttemptNo int,
) (classification.ClassificationOutput, string, string, error) {
	var errs []string
	var lastZeroTagOut *classification.ClassificationOutput
	var lastZeroModel, lastZeroTarget string
	attemptSeq := startAttemptNo

	for idx, prof := range candidates {
		if idx > 0 {
			prevErr := ""
			if len(errs) > 0 {
				prevErr = errs[len(errs)-1]
			}
			s.emitLLMFallbackEvent(taskID, moduleID, candidates[idx-1].ModelName, prof.ModelName, prevErr)
		}

		runOpts := applyLLMProfileToOptions(baseOpts, prof)
		retries := prof.MaxRetries
		if retries < 0 {
			retries = 0
		}
		if retries > 3 {
			retries = 3
		}
		timeoutSec := prof.TimeoutSeconds
		if timeoutSec <= 0 {
			timeoutSec = 90
		}

		for attempt := 0; attempt <= retries; attempt++ {
			if ctx.Err() != nil {
				return classification.ClassificationOutput{}, runOpts.LLMModel, runOpts.TranslateTarget, ctx.Err()
			}
			attemptSeq++
			started := time.Now().UTC()
			attemptCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
			out, err := s.llmCls.ClassifyItemWithExtras(attemptCtx, item, runOpts)
			cancel()
			finished := time.Now().UTC()
			durMS := finished.Sub(started).Milliseconds()

			if err == nil {
				if len(out.Tags) > 0 {
					s.recordAttempt(taskID, attemptSeq, "llm", runOpts.LLMProtocol, runOpts.LLMModel, &prof, "success", durMS, "", started, finished)
					return out, runOpts.LLMModel, runOpts.TranslateTarget, nil
				}
				s.recordAttempt(taskID, attemptSeq, "llm", runOpts.LLMProtocol, runOpts.LLMModel, &prof, "failed", durMS, "no tags assigned", started, finished)
				copyOut := out
				lastZeroTagOut = &copyOut
				lastZeroModel = runOpts.LLMModel
				lastZeroTarget = runOpts.TranslateTarget
				errs = append(errs, fmt.Sprintf("%s: no tags assigned", runOpts.LLMModel))
				break
			}
			s.recordAttempt(taskID, attemptSeq, "llm", runOpts.LLMProtocol, runOpts.LLMModel, &prof, "failed", durMS, err.Error(), started, finished)
			errs = append(errs, fmt.Sprintf("%s#%d: %v", runOpts.LLMModel, attempt+1, err))
			if attempt < retries {
				select {
				case <-ctx.Done():
					return classification.ClassificationOutput{}, runOpts.LLMModel, runOpts.TranslateTarget, ctx.Err()
				case <-time.After(800 * time.Millisecond):
				}
			}
		}
	}

	if lastZeroTagOut != nil {
		return *lastZeroTagOut, lastZeroModel, lastZeroTarget, nil
	}
	return classification.ClassificationOutput{}, candidates[0].ModelName, candidates[0].TranslateTarget, errors.New(strings.Join(errs, " | "))
}

func maskLLMProfileSecret(p model.LLMModelProfile) model.LLMModelProfile {
	if strings.TrimSpace(p.APIKey) != "" {
		p.APIKey = "********"
	}
	return p
}

func (s *ClassificationService) ListLLMProfiles() ([]model.LLMModelProfile, error) {
	list, err := s.clsRepo.ListLLMProfiles()
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i] = maskLLMProfileSecret(list[i])
	}
	return list, nil
}

func (s *ClassificationService) CreateLLMProfile(in model.LLMModelProfile) (*model.LLMModelProfile, error) {
	p := normalizeLLMProfileInput(in)
	if p.ModelName == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if p.DisplayName == "" {
		p.DisplayName = p.ModelName
	}
	if err := s.clsRepo.CreateLLMProfile(&p); err != nil {
		return nil, err
	}
	masked := maskLLMProfileSecret(p)
	return &masked, nil
}

func (s *ClassificationService) UpdateLLMProfile(id uint, in model.LLMModelProfile) (*model.LLMModelProfile, error) {
	existing, err := s.clsRepo.GetLLMProfile(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	p := normalizeLLMProfileInput(in)
	if strings.TrimSpace(in.APIKey) == "********" {
		p.APIKey = existing.APIKey
	}
	if p.ModelName == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if p.DisplayName == "" {
		p.DisplayName = p.ModelName
	}
	p.ID = existing.ID
	if p.Priority <= 0 {
		p.Priority = existing.Priority
	}
	if err := s.clsRepo.UpdateLLMProfile(&p); err != nil {
		return nil, err
	}
	updated, err := s.clsRepo.GetLLMProfile(id)
	if err != nil {
		return nil, err
	}
	masked := maskLLMProfileSecret(*updated)
	return &masked, nil
}

func (s *ClassificationService) DeleteLLMProfile(id uint) error {
	return s.clsRepo.DeleteLLMProfile(id)
}

func (s *ClassificationService) ReorderLLMProfiles(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return s.clsRepo.ReorderLLMProfiles(ids)
}

func (s *ClassificationService) ProbeLLMEndpoint(ctx context.Context, protocol, baseURL, apiKey string) ([]classification.LLMModelCandidate, error) {
	return s.llmCls.ProbeLLMEndpoint(s.resolveGlobalProxyCtx(ctx), protocol, baseURL, apiKey)
}

func normalizeLLMProfileInput(in model.LLMModelProfile) model.LLMModelProfile {
	p := in
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	p.Protocol = strings.ToLower(strings.TrimSpace(p.Protocol))
	switch p.Protocol {
	case "ollama", "openai", "gemini", "claude":
	default:
		p.Protocol = "ollama"
	}
	p.BaseURL = strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if p.BaseURL == "" {
		p.BaseURL = classification.DefaultProtocolBaseURL(p.Protocol)
	}
	p.APIKey = strings.TrimSpace(p.APIKey)
	p.ModelName = strings.TrimSpace(p.ModelName)
	if p.Confidence <= 0 || p.Confidence > 100 {
		p.Confidence = 60
	}
	if p.MaxInputChars < 0 {
		p.MaxInputChars = classification.DefaultMaxInputChars
	}
	p.TruncateStrategy = classification.NormalizeTruncateStrategy(p.TruncateStrategy)
	p.CustomPrompt = strings.TrimSpace(p.CustomPrompt)
	p.TranslateTarget = strings.TrimSpace(p.TranslateTarget)
	if p.TranslateTarget == "" {
		p.TranslateTarget = "zh_CN"
	}
	if p.TranslateTitleMaxLen <= 0 {
		p.TranslateTitleMaxLen = 25
	}
	if p.TranslateSummaryMaxLen <= 0 {
		p.TranslateSummaryMaxLen = 120
	}
	if p.TimeoutSeconds <= 0 {
		p.TimeoutSeconds = 90
	}
	if p.MaxRetries < 0 {
		p.MaxRetries = 0
	}
	if p.MaxRetries > 3 {
		p.MaxRetries = 3
	}
	if p.BatchSize <= 0 {
		p.BatchSize = 5
	}
	if p.BatchSize > 50 {
		p.BatchSize = 50
	}
	p.BatchWaitMode = strings.ToLower(strings.TrimSpace(p.BatchWaitMode))
	switch p.BatchWaitMode {
	case "immediate", "fixed_delay", "wait_full":
	default:
		p.BatchWaitMode = "immediate"
	}
	if p.BatchWaitSeconds <= 0 {
		p.BatchWaitSeconds = 10
	}
	if p.BatchWaitSeconds > 3600 {
		p.BatchWaitSeconds = 3600
	}
	return p
}
