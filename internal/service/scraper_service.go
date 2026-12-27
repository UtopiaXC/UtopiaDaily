package service

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/classification"
	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/module/registry"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/runner"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/runtime"
)

type ModuleActionView struct {
	Key          string `json:"key"`
	Slot         string `json:"slot,omitempty"`
	Type         string `json:"type,omitempty"`
	Icon         string `json:"icon,omitempty"`
	Variant      string `json:"variant,omitempty"`
	Action       string `json:"action,omitempty"`
	Label        string `json:"label"`
	AltLabel     string `json:"alt_label,omitempty"`
	Title        string `json:"title,omitempty"`
	AltTitle     string `json:"alt_title,omitempty"`
	Desc         string `json:"desc,omitempty"`
	AltDesc      string `json:"alt_desc,omitempty"`
	RefreshLabel string `json:"refresh_label,omitempty"`
	AltRefresh   string `json:"alt_refresh_label,omitempty"`
	ResultMode   string `json:"result_mode,omitempty"`
	TargetField  string `json:"target_field,omitempty"`
	PollAction   string `json:"poll_action,omitempty"`
	UIEntry      string `json:"ui_entry,omitempty"`
	Height       string `json:"height,omitempty"`
}

type ModuleFieldView struct {
	Key                string                       `json:"key"`
	Type               string                       `json:"type"`
	Value              any                          `json:"value"`
	Description        string                       `json:"description"`
	Hint               string                       `json:"hint,omitempty"`
	Options            []string                     `json:"options,omitempty"`
	Suggestions        []string                     `json:"suggestions,omitempty"`
	SuggestAction      string                       `json:"suggest_action,omitempty"`
	VisibleWhen        *module.FieldConditionSpec   `json:"visible_when,omitempty"`
	ItemConfigs        []ModuleFieldView            `json:"item_configs,omitempty"`
	OptionConfigs      map[string][]ModuleFieldView `json:"option_configs,omitempty"`
	OptionConfigValues map[string]map[string]any    `json:"option_config_values,omitempty"`
	Secret             bool                         `json:"secret,omitempty"`
	OverrideSystem     bool                         `json:"override_system,omitempty"`
	DefaultFrom        string                       `json:"default_from,omitempty"`
	DisplaySeparator   string                       `json:"display_separator,omitempty"`
	ResolveAction      string                       `json:"resolve_action,omitempty"`
	Actions            []ModuleActionView           `json:"actions,omitempty"`
	SortOrder          int                          `json:"sort_order"`
}

type ModuleTaskView struct {
	ID          uint       `json:"id"`
	TaskKey     string     `json:"task_key"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CronExpr    string     `json:"cron_expr"`
	Enabled     bool       `json:"enabled"`
	LastRunAt   *time.Time `json:"last_run_at,omitempty"`
	LastStatus  string     `json:"last_status"`
	LastError   string     `json:"last_error,omitempty"`
}

type ModuleSummaryView struct {
	ID              string    `json:"module_id"`
	Kind            string    `json:"kind"`
	Source          string    `json:"source"`
	Runtime         string    `json:"runtime"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Version         string    `json:"version"`
	Author          string    `json:"author"`
	Enabled         bool      `json:"is_enable"`
	EnvReady        bool      `json:"env_ready"`
	HasRequirements bool      `json:"has_requirements"`
	ProxyID         *uint     `json:"proxy_id,omitempty"`
	ProxyName       string    `json:"proxy_name,omitempty"`
	TimeoutSeconds  *int      `json:"timeout_seconds,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ModuleDetailView struct {
	ID              string             `json:"module_id"`
	Kind            string             `json:"kind"`
	Source          string             `json:"source"`
	Runtime         string             `json:"runtime"`
	Name            string             `json:"name"`
	Description     string             `json:"description"`
	Version         string             `json:"version"`
	Author          string             `json:"author"`
	Enabled         bool               `json:"is_enable"`
	EnvReady        bool               `json:"env_ready"`
	HasRequirements bool               `json:"has_requirements"`
	ProxyID         *uint              `json:"proxy_id,omitempty"`
	ProxyName       string             `json:"proxy_name,omitempty"`
	TimeoutSeconds  *int               `json:"timeout_seconds,omitempty"`
	Config          []ModuleFieldView  `json:"config"`
	Tasks           []ModuleTaskView   `json:"tasks"`
	Slots           []ModuleActionView `json:"slots,omitempty"`
	Actions         []ModuleActionView `json:"actions,omitempty"`
}

type ScraperService struct {
	reg         *registry.Registry
	modRepo     *repository.ModuleRepository
	scraperRepo *repository.ScraperRepository
	cfgRepo     *repository.ConfigRepository
	classifier  classification.Classifier
	clsSvc      *ClassificationService
	roleRepo    *repository.RoleRepository
	proxySvc    *ProxyService
	bus         *event.Bus
	onReload    func()
}

func NewScraperService(
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	scraperRepo *repository.ScraperRepository,
	cfgRepo *repository.ConfigRepository,
	classifier classification.Classifier,
	bus *event.Bus,
) *ScraperService {
	return &ScraperService{
		reg:         reg,
		modRepo:     modRepo,
		scraperRepo: scraperRepo,
		cfgRepo:     cfgRepo,
		classifier:  classifier,
		bus:         bus,
	}
}

func (s *ScraperService) AttachClassificationService(clsSvc *ClassificationService) {
	s.clsSvc = clsSvc
}

func (s *ScraperService) AttachRoleRepository(roleRepo *repository.RoleRepository) {
	s.roleRepo = roleRepo
}

func (s *ScraperService) AttachProxyService(proxySvc *ProxyService) {
	s.proxySvc = proxySvc
}

func (s *ScraperService) SetOnScheduleReload(fn func()) {
	s.onReload = fn
}

func (s *ScraperService) SyncAllModules() error {
	if err := s.reg.ReloadAll(); err != nil {
		return err
	}
	rtMgr := runtime.DefaultManager()
	loadedIDs := make(map[string]bool)
	for _, m := range s.reg.AllModules() {
		meta := m.Meta()
		loadedIDs[meta.ID] = true
		envReady := true
		if meta.Source == module.SourceExternal && meta.EntryDir != "" {
			envReady = rtMgr.IsEnvReady(meta.Runtime, meta.EntryDir)
		}
		if err := s.modRepo.SyncModule(m, envReady, "", ""); err != nil {
			return err
		}
	}
	s.syncModuleTaxonomies()
	return s.modRepo.ReconcileMissingModules(loadedIDs)
}

func (s *ScraperService) syncModuleTaxonomies() {
	if s.clsSvc == nil {
		return
	}
	locale := "en_US"
	if s.cfgRepo != nil {
		if loc, err := s.cfgRepo.Get("default_locale"); err == nil && strings.TrimSpace(loc) != "" {
			locale = strings.TrimSpace(loc)
		}
	}
	for _, m := range s.reg.AllModules() {
		tp, ok := m.(module.TaxonomyProvider)
		if !ok {
			continue
		}
		spec := tp.DefaultTaxonomy()
		if spec == nil {
			continue
		}
		meta := m.Meta()
		_ = s.clsSvc.SyncModuleTaxonomyProfile(meta.ID, meta.Version, locale, spec)
	}
}

// ReconcileEnabledEnvironments checks enabled external modules on startup and
// rebuilds missing or cross-platform runtime environments automatically.
func (s *ScraperService) ReconcileEnabledEnvironments(ctx context.Context) {
	rtMgr := runtime.DefaultManager()
	for _, m := range s.reg.AllModules() {
		meta := m.Meta()
		if meta.Source != module.SourceExternal || meta.EntryDir == "" {
			continue
		}
		modRec, err := s.modRepo.GetByID(meta.ID)
		if err != nil || !modRec.Enabled {
			continue
		}
		if modRec.EnvReady && rtMgr.IsEnvReady(meta.Runtime, meta.EntryDir) {
			continue
		}
		if _, prepErr := rtMgr.PrepareEnv(ctx, meta.Runtime, meta.EntryDir, nil); prepErr != nil {
			_ = s.modRepo.SetEnvReady(meta.ID, false)
			if s.bus != nil {
				s.bus.Emit(model.EventLevelCritical, model.EventCategoryModule, "event.module.venv_failed", map[string]any{
					"module":  meta.ID,
					"runtime": meta.Runtime,
				}, map[string]any{"detail": prepErr.Error()}, "module", meta.ID)
			}
			continue
		}
		_ = s.modRepo.SetEnvReady(meta.ID, true)
		if s.bus != nil {
			s.bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.venv_ready", map[string]any{
				"module":  meta.ID,
				"runtime": meta.Runtime,
			}, nil, "module", meta.ID)
		}
	}
}

func (s *ScraperService) ReloadAll() error {
	if err := reloadAllModulesCommon(s.reg, s.modRepo, s.bus, s.onReload); err != nil {
		return err
	}
	s.syncModuleTaxonomies()
	return nil
}

func (s *ScraperService) ListModules() ([]ModuleSummaryView, error) {
	list, err := s.modRepo.ListByKind(module.KindScraper)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return buildModuleSummaryList(s.reg, list), nil
}

func (s *ScraperService) GetModuleDetail(id string) (*ModuleDetailView, error) {
	modRec, err := s.modRepo.GetByID(id)
	if err != nil || modRec.Kind != module.KindScraper {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	contract, ok := s.reg.GetModule(id)
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	rows, _ := s.modRepo.GetConfigRows(id)
	jobs, _ := s.modRepo.ListJobsByModule(id)
	return buildModuleDetailView(modRec, contract, rows, jobs), nil
}

func (s *ScraperService) PrepareEnv(ctx context.Context, id string) (string, error) {
	return prepareEnvCommon(ctx, s.reg, s.modRepo, s.proxySvc, s.bus, module.KindScraper, id)
}

func (s *ScraperService) EnableModule(ctx context.Context, id string) error {
	return enableModuleCommon(ctx, s.reg, s.modRepo, s.cfgRepo, s.proxySvc, s.bus, s.onReload, module.KindScraper, id)
}

func (s *ScraperService) DisableModule(id string) error {
	return disableModuleCommon(s.modRepo, s.bus, s.onReload, module.KindScraper, id)
}

func (s *ScraperService) SaveConfig(id string, payload map[string]any) error {
	contract, ok := s.reg.GetScraper(id)
	if !ok {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if err := s.modRepo.SaveConfigValues(id, contract.ConfigSchema(), payload); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func resolveModuleExecutionTimeout(cfgRepo *repository.ConfigRepository, mod *model.Module) time.Duration {
	sec := 30
	if cfgRepo != nil {
		if raw, err := cfgRepo.Get("task_timeout_seconds"); err == nil {
			if parsed, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil && parsed > 0 {
				sec = parsed
			}
		}
	}
	if mod != nil && mod.TimeoutSeconds != nil && *mod.TimeoutSeconds > 0 {
		sec = *mod.TimeoutSeconds
	}
	if sec < 5 {
		sec = 5
	} else if sec > 86400 {
		sec = 86400
	}
	return time.Duration(sec) * time.Second
}

func resolveSystemTimezoneName(cfgRepo *repository.ConfigRepository) string {
	if cfgRepo != nil {
		if raw, err := cfgRepo.Get("timezone"); err == nil {
			tz := strings.TrimSpace(raw)
			if tz != "" && !strings.EqualFold(tz, "auto") {
				if loc, lErr := time.LoadLocation(tz); lErr == nil {
					return loc.String()
				}
			}
		}
	}
	return config.DetectDefaultTimezone()
}

func applyModuleRuntimeContext(
	ctx context.Context,
	cfgRepo *repository.ConfigRepository,
	proxySvc *ProxyService,
	mod *model.Module,
) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if proxySvc != nil {
		ctx = proxySvc.ResolveContextForModule(ctx, mod)
	}
	if tz := resolveSystemTimezoneName(cfgRepo); tz != "" {
		ctx = runner.WithPluginTimezone(ctx, tz)
	}
	timeout := resolveModuleExecutionTimeout(cfgRepo, mod)
	ctx = netutil.WithTimeout(ctx, timeout)
	ctx = runner.WithPluginTimeout(ctx, timeout)
	return context.WithTimeout(ctx, timeout)
}

func (s *ScraperService) TestConfig(ctx context.Context, id string, overrides map[string]any) (module.TestResult, error) {
	contract, ok := s.reg.GetScraper(id)
	if !ok {
		return module.TestResult{}, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	modRec, _ := s.modRepo.GetByID(id)
	testCtx, cancel := applyModuleRuntimeContext(ctx, s.cfgRepo, s.proxySvc, modRec)
	defer cancel()
	rows, _ := s.modRepo.GetConfigRows(id)
	sysMap, _ := s.cfgRepo.GetMap()
	acc := repository.NewMemoryConfigAccessor(contract.ConfigSchema(), overrides, rows, sysMap)
	return contract.TestConfig(testCtx, acc), nil
}

type scheduleTriggerKey struct{}

// WithScheduleTrigger tags ctx with the execution trigger source ("manual" or "schedule").
func WithScheduleTrigger(ctx context.Context, trigger string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, scheduleTriggerKey{}, trigger)
}

func scheduleTriggerFromContext(ctx context.Context) string {
	if ctx != nil {
		if v, ok := ctx.Value(scheduleTriggerKey{}).(string); ok && v != "" {
			return v
		}
	}
	return "manual"
}

type RunTaskResult struct {
	Fetched  int `json:"fetched"`
	Inserted int `json:"inserted"`
}

func (s *ScraperService) RunTask(ctx context.Context, id, taskKey string) (int, error) {
	res, err := s.RunTaskDetailed(ctx, id, taskKey)
	if err != nil {
		return 0, err
	}
	return res.Inserted, nil
}

func (s *ScraperService) RunTaskDetailed(ctx context.Context, id, taskKey string) (*RunTaskResult, error) {
	startedAt := time.Now().UTC()
	triggerType := scheduleTriggerFromContext(ctx)
	recordHistory := func(status string, fetched, inserted int, errMsg string) {
		finishedAt := time.Now().UTC()
		_ = s.modRepo.CreateScheduleExecutionLog(&model.ScheduleExecutionLog{
			ModuleID:      id,
			ModuleKind:    module.KindScraper,
			TaskKey:       taskKey,
			TriggerType:   triggerType,
			Status:        status,
			FetchedCount:  fetched,
			InsertedCount: inserted,
			DurationMS:    finishedAt.Sub(startedAt).Milliseconds(),
			ErrorMessage:  errMsg,
			StartedAt:     startedAt,
			FinishedAt:    &finishedAt,
		})
	}

	contract, ok := s.reg.GetScraper(id)
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	modRec, err := s.modRepo.GetByID(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if !modRec.Enabled {
		_ = s.modRepo.RecordScheduleRun(id, taskKey, "failed", "module is not enabled")
		recordHistory("failed", 0, 0, "module is not enabled")
		return nil, common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleNotEnabled)
	}
	if meta := contract.Meta(); meta.Source == module.SourceExternal {
		rtMgr := runtime.DefaultManager()
		if !modRec.EnvReady || (meta.EntryDir != "" && !rtMgr.IsEnvReady(meta.Runtime, meta.EntryDir)) {
			if !modRec.EnvReady {
				_ = s.modRepo.RecordScheduleRun(id, taskKey, "failed", "module runtime environment is not initialized")
				recordHistory("failed", 0, 0, "module runtime environment is not initialized")
				return nil, common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleEnvNotReady)
			}
			_ = s.modRepo.SetEnvReady(id, false)
			_ = s.modRepo.RecordScheduleRun(id, taskKey, "failed", "module runtime environment verification failed")
			recordHistory("failed", 0, 0, "module runtime environment verification failed")
			return nil, common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleEnvNotReady)
		}
	}

	rows, _ := s.modRepo.GetConfigRows(id)
	sysMap, _ := s.cfgRepo.GetMap()
	acc := repository.NewDBConfigAccessor(contract.ConfigSchema(), rows, sysMap)
	runCtx, cancelRun := applyModuleRuntimeContext(ctx, s.cfgRepo, s.proxySvc, modRec)
	defer cancelRun()

	items, scrapeErr := contract.Scrape(runCtx, taskKey, acc)
	if scrapeErr != nil {
		_ = s.modRepo.RecordScheduleRun(id, taskKey, "failed", scrapeErr.Error())
		recordHistory("failed", 0, 0, scrapeErr.Error())
		if s.bus != nil {
			s.bus.Emit(model.EventLevelCritical, model.EventCategoryTask, "event.scraper.failed", map[string]any{
				"module": id,
				"task":   taskKey,
			}, map[string]any{"error": scrapeErr.Error()}, "scraper", id)
		}
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrModuleExecutionFailed, map[string]any{"detail": scrapeErr.Error()})
	}

	inserted, savedRecords, saveErr := s.scraperRepo.SaveScrapedItems(id, taskKey, items)
	if saveErr != nil {
		_ = s.modRepo.RecordScheduleRun(id, taskKey, "failed", saveErr.Error())
		recordHistory("failed", len(items), 0, saveErr.Error())
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}

	if inserted > 0 {
		if s.clsSvc != nil {
			_, _ = s.clsSvc.EnqueueSavedResults(savedRecords)
		} else if s.classifier != nil {
			inputs := make([]classification.InputItem, 0, len(savedRecords))
			idByFP := make(map[string]uint, len(savedRecords))
			for _, rec := range savedRecords {
				inputs = append(inputs, classification.InputItem{
					Fingerprint: rec.Fingerprint,
					Title:       rec.Title,
					Summary:     rec.Summary,
					Content:     rec.Content,
					SourceName:  rec.Source,
				})
				idByFP[rec.Fingerprint] = rec.ID
			}
			if results, clsErr := s.classifier.ClassifyBatch(ctx, inputs); clsErr == nil {
				for _, cr := range results {
					if len(cr.Tags) > 0 {
						if rid, exists := idByFP[cr.Fingerprint]; exists {
							_ = s.scraperRepo.AttachTags(rid, cr.Tags)
						}
					}
				}
			}
		}
	}

	_ = s.modRepo.RecordScheduleRun(id, taskKey, "success", "")
	recordHistory("success", len(items), inserted, "")
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategoryTask, "event.scraper.completed", map[string]any{
			"module":   id,
			"task":     taskKey,
			"inserted": inserted,
		}, map[string]any{"total_fetched": len(items), "inserted": inserted}, "scraper", id)
	}
	return &RunTaskResult{
		Fetched:  len(items),
		Inserted: inserted,
	}, nil
}

type ModuleActionRequest struct {
	Config  map[string]any `json:"config,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

func (s *ScraperService) ExecuteAction(ctx context.Context, id, actionKey string, req ModuleActionRequest) (map[string]any, error) {
	return executeModuleActionCommon(ctx, s.reg, s.modRepo, s.cfgRepo, s.proxySvc, module.KindScraper, id, actionKey, req)
}

func fieldDeclaresAction(fields []module.ConfigFieldSpec, actionKey string) bool {
	for _, field := range fields {
		if field.ResolveAction == actionKey || field.SuggestAction == actionKey {
			return true
		}
		for _, act := range field.Actions {
			if act.Key == actionKey || act.Action == actionKey || act.PollAction == actionKey {
				return true
			}
		}
		if len(field.ItemConfigs) > 0 && fieldDeclaresAction(field.ItemConfigs, actionKey) {
			return true
		}
		for _, subFields := range field.OptionConfigs {
			if fieldDeclaresAction(subFields, actionKey) {
				return true
			}
		}
	}
	return false
}

func isDeclaredAction(contract module.Module, actionKey string) bool {
	if ap, ok := contract.(module.ActionProvider); ok {
		for _, act := range ap.ModuleActions() {
			if act.Key == actionKey || act.Action == actionKey || act.PollAction == actionKey {
				return true
			}
		}
	}
	return fieldDeclaresAction(contract.ConfigSchema(), actionKey)
}

// ResolvePluginUIAsset safely reads a static asset inside an external plugin's ui/ directory.
func (s *ScraperService) ResolvePluginUIAsset(kind, moduleID, reqPath string) ([]byte, string, error) {
	kind = strings.TrimSpace(kind)
	moduleID = strings.TrimSpace(moduleID)
	if (kind != module.KindScraper && kind != module.KindPush) || moduleID == "" || strings.ContainsAny(moduleID, "/\\") {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	contract, ok := s.reg.GetModule(moduleID)
	if !ok {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	meta := contract.Meta()
	if meta.Kind != kind || meta.Source != module.SourceExternal || meta.EntryDir == "" {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	uiRoot, err := filepath.Abs(filepath.Join(meta.EntryDir, "ui"))
	if err != nil {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	cleaned := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
	if cleaned == "" || cleaned == "." {
		cleaned = "index.html"
	}
	// Strip optional leading "ui/" so both ui_entry="ui/panel.html" and direct asset URLs resolve under uiRoot.
	cleaned = strings.TrimPrefix(cleaned, "ui/")
	if cleaned == "" || cleaned == "." {
		cleaned = "index.html"
	}
	target := filepath.Join(uiRoot, filepath.FromSlash(cleaned))
	if !strings.HasPrefix(target, uiRoot+string(filepath.Separator)) && target != uiRoot {
		return nil, "", common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, "", common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	ctype := mime.TypeByExtension(filepath.Ext(target))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	return data, ctype, nil
}

func executeModuleActionCommon(
	ctx context.Context,
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	cfgRepo *repository.ConfigRepository,
	proxySvc *ProxyService,
	expectedKind, id, actionKey string,
	req ModuleActionRequest,
) (map[string]any, error) {
	actionKey = strings.TrimSpace(actionKey)
	if actionKey == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	modRec, err := modRepo.GetByID(id)
	if err != nil || modRec.Kind != expectedKind {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	contract, ok := reg.GetModule(id)
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if !isDeclaredAction(contract, actionKey) {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
			"detail": "action is not declared by module",
		})
	}
	executor, ok := contract.(module.ActionExecutor)
	if !ok {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
			"detail": "module does not support actions",
		})
	}
	actCtx, cancelAct := applyModuleRuntimeContext(ctx, cfgRepo, proxySvc, modRec)
	defer cancelAct()
	rows, _ := modRepo.GetConfigRows(id)
	var sysMap map[string]string
	if cfgRepo != nil {
		sysMap, _ = cfgRepo.GetMap()
	}
	acc := repository.NewMemoryConfigAccessor(contract.ConfigSchema(), req.Config, rows, sysMap)
	res, execErr := executor.ExecuteAction(actCtx, actionKey, acc, req.Payload)
	if execErr != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrModuleExecutionFailed, map[string]any{
			"detail": execErr.Error(),
		})
	}
	out := make(map[string]any)
	for k, v := range res.Data {
		out[k] = v
	}
	if rawPatch, ok := out["config_patch"].(map[string]any); ok && len(rawPatch) > 0 {
		schema := contract.ConfigSchema()
		if err := modRepo.SaveConfigValues(id, schema, rawPatch); err != nil {
			return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
		secretKeys := make(map[string]bool)
		for _, spec := range schema {
			if spec.Secret || spec.Type == "password" {
				secretKeys[spec.Key] = true
			}
		}
		sanitized := make(map[string]any, len(rawPatch))
		for k, v := range rawPatch {
			if secretKeys[k] && v != nil && strings.TrimSpace(fmt.Sprintf("%v", v)) != "" {
				sanitized[k] = "********"
			} else {
				sanitized[k] = v
			}
		}
		out["config_patch"] = sanitized
	}
	if res.Message != "" {
		out["message"] = res.Message
	}
	return out, nil
}

func buildModuleFieldView(modID string, i18nPrefix string, spec module.ConfigFieldSpec, rowMap map[string]model.ModuleConfig) ModuleFieldView {
	var val any = spec.DefaultValue
	if module.IsArrayFieldType(spec.Type) {
		val = spec.DefaultItems
		if val == nil {
			val = []string{}
		}
	} else if spec.Type == "bool" || spec.Type == "boolean" {
		val = spec.DefaultValue == "true" || spec.DefaultValue == "1"
	}

	if rowMap != nil {
		if row, ok := rowMap[spec.Key]; ok {
			switch spec.Type {
			case "array", "multiselect":
				arr := make([]string, 0, len(row.Items))
				for _, it := range row.Items {
					arr = append(arr, it.ItemValue)
				}
				val = arr
			case "bool", "boolean":
				val = row.ScalarValue == "true" || row.ScalarValue == "1"
			case "int":
				val = row.ScalarValue
			default:
				if spec.Secret && row.ScalarValue != "" {
					val = "********"
				} else {
					val = row.ScalarValue
				}
			}
		} else if spec.Secret && spec.DefaultValue != "" {
			val = "********"
		}
	} else if spec.Secret && spec.DefaultValue != "" {
		val = "********"
	}

	var fieldActions []ModuleActionView
	for _, a := range spec.Actions {
		actType := a.Type
		if actType == "" {
			actType = "button"
		}
		actName := a.Action
		if actName == "" && actType == "button" && a.UIEntry == "" {
			actName = a.Key
		}
		fieldActions = append(fieldActions, ModuleActionView{
			Key:         a.Key,
			Slot:        "field",
			Type:        actType,
			Icon:        a.Icon,
			Variant:     a.Variant,
			Action:      actName,
			Label:       fmt.Sprintf("module.%s.config.%s%s.action.%s.label", modID, i18nPrefix, spec.Key, a.Key),
			ResultMode:  a.ResultMode,
			TargetField: a.TargetField,
			PollAction:  a.PollAction,
			UIEntry:     a.UIEntry,
			Height:      a.Height,
		})
	}

	var itemCfgs []ModuleFieldView
	subPrefix := i18nPrefix + spec.Key + ".sub."
	for _, sub := range spec.ItemConfigs {
		itemCfgs = append(itemCfgs, buildModuleFieldView(modID, subPrefix, sub, nil))
	}
	var optCfgs map[string][]ModuleFieldView
	if len(spec.OptionConfigs) > 0 {
		optCfgs = make(map[string][]ModuleFieldView, len(spec.OptionConfigs))
		for optKey, subList := range spec.OptionConfigs {
			views := make([]ModuleFieldView, 0, len(subList))
			for _, sub := range subList {
				views = append(views, buildModuleFieldView(modID, subPrefix, sub, nil))
			}
			optCfgs[optKey] = views
		}
	}
	var optVals map[string]map[string]any
	if rowMap != nil && (len(spec.ItemConfigs) > 0 || len(spec.OptionConfigs) > 0) {
		if optRow, ok := rowMap[module.OptionConfigKey(spec.Key)]; ok && optRow.ScalarValue != "" {
			optVals = repository.MaskOptionConfigsJSON(spec, optRow.ScalarValue)
		}
	}

	return ModuleFieldView{
		Key:                spec.Key,
		Type:               spec.Type,
		Value:              val,
		Description:        fmt.Sprintf("module.%s.config.%s%s.desc", modID, i18nPrefix, spec.Key),
		Hint:               fmt.Sprintf("module.%s.config.%s%s.hint", modID, i18nPrefix, spec.Key),
		Options:            spec.Options,
		Suggestions:        spec.Suggestions,
		SuggestAction:      spec.SuggestAction,
		VisibleWhen:        spec.VisibleWhen,
		ItemConfigs:        itemCfgs,
		OptionConfigs:      optCfgs,
		OptionConfigValues: optVals,
		Secret:             spec.Secret,
		OverrideSystem:     spec.OverrideSystem,
		DefaultFrom:        spec.DefaultFrom,
		DisplaySeparator:   spec.DisplaySeparator,
		ResolveAction:      spec.ResolveAction,
		Actions:            fieldActions,
		SortOrder:          spec.SortOrder,
	}
}

func buildModuleDetailView(modRec *model.Module, contract module.Module, rows []model.ModuleConfig, jobs []model.ScheduleJob) *ModuleDetailView {
	rowMap := make(map[string]model.ModuleConfig, len(rows))
	for _, r := range rows {
		rowMap[r.ConfigKey] = r
	}

	schema := contract.ConfigSchema()
	fields := make([]ModuleFieldView, 0, len(schema))
	for _, spec := range schema {
		fields = append(fields, buildModuleFieldView(modRec.ID, "", spec, rowMap))
	}

	var modSlots []ModuleActionView
	if ap, ok := contract.(module.ActionProvider); ok {
		for _, act := range ap.ModuleActions() {
			slotName := act.Slot
			if slotName == "" {
				slotName = "header"
			}
			actType := act.Type
			if actType == "" {
				if act.UIEntry != "" && act.ResultMode == "" && act.Action == "" {
					actType = "ui"
				} else {
					actType = "button"
				}
			}
			actName := act.Action
			if actName == "" && actType == "button" && act.UIEntry == "" {
				actName = act.Key
			}
			modSlots = append(modSlots, ModuleActionView{
				Key:          act.Key,
				Slot:         slotName,
				Type:         actType,
				Icon:         act.Icon,
				Variant:      act.Variant,
				Action:       actName,
				Label:        fmt.Sprintf("module.%s.slot.%s.label", modRec.ID, act.Key),
				AltLabel:     fmt.Sprintf("module.%s.action.%s.label", modRec.ID, act.Key),
				Title:        fmt.Sprintf("module.%s.slot.%s.title", modRec.ID, act.Key),
				AltTitle:     fmt.Sprintf("module.%s.action.%s.title", modRec.ID, act.Key),
				Desc:         fmt.Sprintf("module.%s.slot.%s.desc", modRec.ID, act.Key),
				AltDesc:      fmt.Sprintf("module.%s.action.%s.desc", modRec.ID, act.Key),
				RefreshLabel: fmt.Sprintf("module.%s.slot.%s.refresh", modRec.ID, act.Key),
				AltRefresh:   fmt.Sprintf("module.%s.action.%s.refresh", modRec.ID, act.Key),
				ResultMode:   act.ResultMode,
				TargetField:  act.TargetField,
				PollAction:   act.PollAction,
				UIEntry:      act.UIEntry,
				Height:       act.Height,
			})
		}
	}

	tasks := make([]ModuleTaskView, 0, len(jobs))
	for _, j := range jobs {
		tasks = append(tasks, ModuleTaskView{
			ID:          j.ID,
			TaskKey:     j.TaskKey,
			Name:        j.NameKey,
			Description: j.DescriptionKey,
			CronExpr:    j.CronExpr,
			Enabled:     j.Enabled,
			LastRunAt:   j.LastRunAt,
			LastStatus:  j.LastStatus,
			LastError:   j.LastError,
		})
	}

	hasReq := false
	rt := modRec.Runtime
	if rt == "" {
		rt = runtime.RuntimeBuiltin
	}
	if meta := contract.Meta(); meta.Source == module.SourceExternal && meta.EntryDir != "" {
		if meta.Runtime != "" {
			rt = meta.Runtime
		}
		hasReq = runtime.DefaultManager().HasDependencies(rt, meta.EntryDir)
	}

	proxyName := ""
	if modRec.Proxy != nil {
		proxyName = modRec.Proxy.Name
	}

	return &ModuleDetailView{
		ID:              modRec.ID,
		Kind:            modRec.Kind,
		Source:          modRec.Source,
		Runtime:         rt,
		Name:            modRec.NameKey,
		Description:     modRec.DescriptionKey,
		Version:         modRec.Version,
		Author:          modRec.Author,
		Enabled:         modRec.Enabled,
		EnvReady:        modRec.EnvReady,
		HasRequirements: hasReq,
		ProxyID:         modRec.ProxyID,
		ProxyName:       proxyName,
		TimeoutSeconds:  modRec.TimeoutSeconds,
		Config:          fields,
		Tasks:           tasks,
		Slots:           modSlots,
		Actions:         modSlots,
	}
}

func buildModuleSummaryList(reg *registry.Registry, list []model.Module) []ModuleSummaryView {
	rtMgr := runtime.DefaultManager()
	out := make([]ModuleSummaryView, 0, len(list))
	for _, m := range list {
		contract, ok := reg.GetModule(m.ID)
		if !ok {
			continue
		}
		hasReq := false
		rt := m.Runtime
		if rt == "" {
			rt = runtime.RuntimeBuiltin
		}
		meta := contract.Meta()
		if meta.Runtime != "" {
			rt = meta.Runtime
		}
		if meta.Source == module.SourceExternal && meta.EntryDir != "" {
			hasReq = rtMgr.HasDependencies(rt, meta.EntryDir)
		}
		proxyName := ""
		if m.Proxy != nil {
			proxyName = m.Proxy.Name
		}
		out = append(out, ModuleSummaryView{
			ID:              m.ID,
			Kind:            m.Kind,
			Source:          m.Source,
			Runtime:         rt,
			Name:            m.NameKey,
			Description:     m.DescriptionKey,
			Version:         m.Version,
			Author:          m.Author,
			Enabled:         m.Enabled,
			EnvReady:        m.EnvReady,
			HasRequirements: hasReq,
			ProxyID:         m.ProxyID,
			ProxyName:       proxyName,
			TimeoutSeconds:  m.TimeoutSeconds,
			CreatedAt:       m.CreatedAt,
			UpdatedAt:       m.UpdatedAt,
		})
	}
	return out
}

func reloadAllModulesCommon(
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	bus *event.Bus,
	onReload func(),
) error {
	if err := reg.ReloadAll(); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrOperationFailed)
	}
	rtMgr := runtime.DefaultManager()
	loadedIDs := make(map[string]bool)
	for _, m := range reg.AllModules() {
		meta := m.Meta()
		loadedIDs[meta.ID] = true
		envReady := true
		if meta.Source == module.SourceExternal && meta.EntryDir != "" {
			envReady = rtMgr.IsEnvReady(meta.Runtime, meta.EntryDir)
		}
		if err := modRepo.SyncModule(m, envReady, "", ""); err != nil {
			return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
	}
	if err := modRepo.ReconcileMissingModules(loadedIDs); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if onReload != nil {
		onReload()
	}
	if bus != nil {
		bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.reloaded", nil, nil, "module", "")
	}
	return nil
}

func prepareEnvCommon(
	ctx context.Context,
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	proxySvc *ProxyService,
	bus *event.Bus,
	expectedKind, id string,
) (string, error) {
	contract, ok := reg.GetModule(id)
	if !ok {
		return "", common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	meta := contract.Meta()
	if meta.Kind != expectedKind {
		return "", common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if meta.Source != module.SourceExternal || meta.EntryDir == "" {
		return "", nil
	}
	if proxySvc != nil {
		ctx = proxySvc.ResolveContextForModuleID(ctx, id)
	}
	out, err := runtime.DefaultManager().PrepareEnv(ctx, meta.Runtime, meta.EntryDir, nil)
	if err != nil {
		_ = modRepo.SetEnvReady(id, false)
		if bus != nil {
			bus.Emit(model.EventLevelCritical, model.EventCategoryModule, "event.module.venv_failed", map[string]any{
				"module":  id,
				"runtime": meta.Runtime,
			}, map[string]any{"detail": err.Error(), "output": out}, "module", id)
		}
		return out, common.NewAPIError(http.StatusInternalServerError, common.ErrPluginDependencyFailed, map[string]any{"detail": err.Error()})
	}
	_ = modRepo.SetEnvReady(id, true)
	if bus != nil {
		bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.venv_ready", map[string]any{
			"module":  id,
			"runtime": meta.Runtime,
		}, nil, "module", id)
	}
	return out, nil
}

func enableModuleCommon(
	ctx context.Context,
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	cfgRepo *repository.ConfigRepository,
	proxySvc *ProxyService,
	bus *event.Bus,
	onReload func(),
	expectedKind, id string,
) error {
	modRec, err := modRepo.GetByID(id)
	if err != nil || modRec.Kind != expectedKind {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	contract, ok := reg.GetModule(id)
	if !ok {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if proxySvc != nil {
		ctx = proxySvc.ResolveContextForModule(ctx, modRec)
	}
	meta := contract.Meta()
	rtMgr := runtime.DefaultManager()
	if meta.Source == module.SourceExternal && meta.EntryDir != "" {
		if !rtMgr.IsEnvReady(meta.Runtime, meta.EntryDir) {
			if _, err := rtMgr.PrepareEnv(ctx, meta.Runtime, meta.EntryDir, nil); err != nil {
				_ = modRepo.SetEnvReady(id, false)
				if bus != nil {
					bus.Emit(model.EventLevelCritical, model.EventCategoryModule, "event.module.venv_failed", map[string]any{
						"module":  id,
						"runtime": meta.Runtime,
					}, map[string]any{"detail": err.Error()}, "module", id)
				}
				return common.NewAPIError(http.StatusInternalServerError, common.ErrPluginDependencyFailed, map[string]any{"detail": err.Error()})
			}
			_ = modRepo.SetEnvReady(id, true)
			if bus != nil {
				bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.venv_ready", map[string]any{
					"module":  id,
					"runtime": meta.Runtime,
				}, nil, "module", id)
			}
		}
	}

	if tester, ok := contract.(interface {
		TestConfig(context.Context, module.ConfigAccessor) module.TestResult
	}); ok {
		rows, _ := modRepo.GetConfigRows(id)
		var sysMap map[string]string
		if cfgRepo != nil {
			sysMap, _ = cfgRepo.GetMap()
		}
		acc := repository.NewDBConfigAccessor(contract.ConfigSchema(), rows, sysMap)
		testCtx, cancelTest := applyModuleRuntimeContext(ctx, cfgRepo, proxySvc, modRec)
		testRes := tester.TestConfig(testCtx, acc)
		cancelTest()
		if !testRes.Success {
			detail := strings.TrimSpace(testRes.Detail)
			if detail == "" {
				detail = strings.TrimSpace(testRes.MessageKey)
			}
			return common.NewAPIError(http.StatusBadRequest, common.ErrModuleTestFailed, map[string]any{"detail": detail})
		}
	}

	if err := modRepo.SetEnabled(id, true); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if onReload != nil {
		onReload()
	}
	if bus != nil {
		bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.enabled", map[string]any{
			"module": id,
		}, nil, "module", id)
	}
	return nil
}

func disableModuleCommon(
	modRepo *repository.ModuleRepository,
	bus *event.Bus,
	onReload func(),
	expectedKind, id string,
) error {
	modRec, err := modRepo.GetByID(id)
	if err != nil || modRec.Kind != expectedKind {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if err := modRepo.SetEnabled(id, false); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if onReload != nil {
		onReload()
	}
	if bus != nil {
		bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.module.disabled", map[string]any{
			"module": id,
		}, nil, "module", id)
	}
	return nil
}

type ModuleRoleAccessItem struct {
	RoleID      uint   `json:"role_id"`
	RoleName    string `json:"role_name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
	Allowed     bool   `json:"allowed"`
}

func (s *ScraperService) GetModuleRoleAccess(moduleID string) ([]ModuleRoleAccessItem, error) {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindScraper {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if s.roleRepo == nil {
		return []ModuleRoleAccessItem{}, nil
	}
	roles, err := s.roleRepo.ListRolesWithCounts()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	allowedRoleIDs, err := s.roleRepo.GetAllowedRoleIDsForModule(moduleID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	allowedSet := make(map[uint]bool, len(allowedRoleIDs))
	for _, rid := range allowedRoleIDs {
		allowedSet[rid] = true
	}
	out := make([]ModuleRoleAccessItem, 0, len(roles))
	for _, r := range roles {
		isAdmin := strings.EqualFold(r.Name, "admin")
		out = append(out, ModuleRoleAccessItem{
			RoleID:      r.ID,
			RoleName:    r.Name,
			Description: r.Description,
			IsSystem:    r.IsSystem,
			Allowed:     isAdmin || allowedSet[r.ID],
		})
	}
	return out, nil
}

func (s *ScraperService) SaveModuleRoleAccess(moduleID string, roleIDs []uint) error {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindScraper {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if s.roleRepo == nil {
		return nil
	}
	// Filter out admin role ID from stored whitelist since admin is unconditionally allowed
	var filtered []uint
	if adminRole, aErr := s.roleRepo.FindByName("admin"); aErr == nil && adminRole != nil {
		for _, rid := range roleIDs {
			if rid != 0 && rid != adminRole.ID {
				filtered = append(filtered, rid)
			}
		}
	} else {
		filtered = roleIDs
	}
	if err := s.roleRepo.SetAllowedRoleIDsForModule(moduleID, filtered); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ScraperService) SetModuleProxy(moduleID string, proxyID *uint) error {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindScraper {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if proxyID != nil && *proxyID > 0 && s.proxySvc != nil {
		if _, pErr := s.proxySvc.proxyRepo.GetByID(*proxyID); pErr != nil {
			return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
		}
	}
	if err := s.modRepo.SetProxyID(moduleID, proxyID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ScraperService) SetModuleTimeout(moduleID string, timeoutSeconds *int) error {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindScraper {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if timeoutSeconds != nil && *timeoutSeconds > 0 {
		v := *timeoutSeconds
		if v < 5 || v > 86400 {
			return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
		}
	} else {
		timeoutSeconds = nil
	}
	if err := s.modRepo.SetTimeoutSeconds(moduleID, timeoutSeconds); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}
