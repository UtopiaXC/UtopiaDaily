package service

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/module/registry"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/runtime"
	"github.com/UtopiaXC/UtopiaDaily/internal/scheduler"
)

type PushScheduleDTO struct {
	ID        uint   `json:"id,omitempty"`
	TimeOfDay string `json:"time_of_day"`
	Frequency string `json:"frequency"`
}

type PushSourceRuleDTO struct {
	ScraperModuleID       string `json:"scraper_module_id"`
	OverrideGlobal        bool   `json:"override_global"`
	MaxItemsOverride      int    `json:"max_items_override"`
	LookbackHoursOverride int    `json:"lookback_hours_override"`
	ShowTags              *bool  `json:"show_tags"`
	ShowSummary           *bool  `json:"show_summary"`
	ShowAuthor            *bool  `json:"show_author"`
	UseAITitle            bool   `json:"use_ai_title"`
	UseTranslatedTitle    bool   `json:"use_translated_title"`
	UseAISummary          bool   `json:"use_ai_summary"`
	UseTranslatedSummary  bool   `json:"use_translated_summary"`
	CollapseLongContent   bool   `json:"collapse_long_content"`
	MaxContentLength      int    `json:"max_content_length"`
	MaxImageCount         int    `json:"max_image_count"`
	SummaryOnly           bool   `json:"summary_only"`
	TagMatchMode          string `json:"tag_match_mode"`
	TagIDs                []uint `json:"tag_ids"`
}

type UserPushModuleOptionDTO struct {
	ModuleSummaryView
	UserConfig []ModuleFieldView `json:"user_config,omitempty"`
}

type UserPushSubscriptionDTO struct {
	ID                   uint                      `json:"id"`
	Name                 string                    `json:"name"`
	PushModuleID         string                    `json:"push_module_id"`
	PushModuleIDs        []string                  `json:"push_module_ids"`
	ChannelConfigs       map[string]map[string]any `json:"channel_configs,omitempty"`
	ThemeID              string                    `json:"theme_id,omitempty"`
	Enabled              bool                      `json:"enabled"`
	Target               string                    `json:"target"`
	CronExpr             string                    `json:"cron_expr,omitempty"`
	Schedules            []PushScheduleDTO         `json:"schedules"`
	DigestTitle          string                    `json:"digest_title"`
	MaxItems             int                       `json:"max_items"`
	LookbackHours        int                       `json:"lookback_hours"`
	ShowTags             *bool                     `json:"show_tags"`
	ShowSummary          *bool                     `json:"show_summary"`
	ShowAuthor           *bool                     `json:"show_author"`
	UseAITitle           bool                      `json:"use_ai_title"`
	UseTranslatedTitle   bool                      `json:"use_translated_title"`
	UseAISummary         bool                      `json:"use_ai_summary"`
	UseTranslatedSummary bool                      `json:"use_translated_summary"`
	CollapseLongContent  bool                      `json:"collapse_long_content"`
	MaxContentLength     int                       `json:"max_content_length"`
	MaxImageCount        int                       `json:"max_image_count"`
	SourceIDs            []string                  `json:"source_ids,omitempty"`
	SourceRules          []PushSourceRuleDTO       `json:"source_rules"`
	LastPushedAt         *time.Time                `json:"last_pushed_at,omitempty"`
}

type UserPushQuotasDTO struct {
	MaxTasks           int `json:"max_tasks"`
	MaxSchedules       int `json:"max_schedules"`
	MinIntervalMinutes int `json:"min_interval_minutes"`
}

type SourceTagOptionDTO struct {
	ID       uint     `json:"id"`
	Name     string   `json:"name"`
	Keywords []string `json:"keywords,omitempty"`
}

type SourceTagGroupDTO struct {
	ID   uint                 `json:"id"`
	Name string               `json:"name"`
	Tags []SourceTagOptionDTO `json:"tags"`
}

type SourceClassificationMetaDTO struct {
	ModuleID              string              `json:"module_id"`
	ClassificationEnabled bool                `json:"classification_enabled"`
	Provider              string              `json:"provider"`
	ProfileID             uint                `json:"profile_id"`
	ProfileName           string              `json:"profile_name,omitempty"`
	Groups                []SourceTagGroupDTO `json:"groups"`
}

type PushService struct {
	reg         *registry.Registry
	modRepo     *repository.ModuleRepository
	pushRepo    *repository.PushRepository
	scraperRepo *repository.ScraperRepository
	cfgRepo     *repository.ConfigRepository
	userRepo    *repository.UserRepository
	clsRepo     *repository.ClassificationRepository
	roleRepo    *repository.RoleRepository
	proxySvc    *ProxyService
	themeSvc    *ThemeService
	bus         *event.Bus
	onReload    func()
}

func NewPushService(
	reg *registry.Registry,
	modRepo *repository.ModuleRepository,
	pushRepo *repository.PushRepository,
	scraperRepo *repository.ScraperRepository,
	cfgRepo *repository.ConfigRepository,
	userRepo *repository.UserRepository,
	bus *event.Bus,
) *PushService {
	return &PushService{
		reg:         reg,
		modRepo:     modRepo,
		pushRepo:    pushRepo,
		scraperRepo: scraperRepo,
		cfgRepo:     cfgRepo,
		userRepo:    userRepo,
		bus:         bus,
	}
}

func (s *PushService) SetOnScheduleReload(fn func()) {
	s.onReload = fn
}

func (s *PushService) AttachThemeService(ts *ThemeService) {
	s.themeSvc = ts
}

func (s *PushService) AttachClassificationRepository(clsRepo *repository.ClassificationRepository) {
	s.clsRepo = clsRepo
}

func (s *PushService) AttachRoleRepository(roleRepo *repository.RoleRepository) {
	s.roleRepo = roleRepo
}

func (s *PushService) AttachProxyService(proxySvc *ProxyService) {
	s.proxySvc = proxySvc
}

func (s *PushService) resolveUserAllowedModules(userID uint) (bool, map[string]bool) {
	if s.roleRepo == nil || s.userRepo == nil || userID == 0 {
		return true, nil
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil || user == nil {
		return false, map[string]bool{}
	}
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	isAdmin, _, allowedSet := ResolveAllowedModuleSet(s.roleRepo, user.RoleID, roleName)
	return isAdmin, allowedSet
}

func (s *PushService) FilterAllowedScraperModules(userID uint, mods []ModuleSummaryView) []ModuleSummaryView {
	isAdmin, allowedSet := s.resolveUserAllowedModules(userID)
	if isAdmin {
		return mods
	}
	out := make([]ModuleSummaryView, 0, len(mods))
	for _, m := range mods {
		if allowedSet[m.ID] {
			out = append(out, m)
		}
	}
	return out
}

func (s *PushService) ListUserSourceClassificationMetaForUser(userID uint) []SourceClassificationMetaDTO {
	all := ResolveSourceClassificationMeta(s.modRepo, s.clsRepo, s.cfgRepo)
	isAdmin, allowedSet := s.resolveUserAllowedModules(userID)
	if isAdmin {
		return all
	}
	out := make([]SourceClassificationMetaDTO, 0, len(all))
	for _, item := range all {
		if allowedSet[item.ModuleID] {
			out = append(out, item)
		}
	}
	return out
}

func (s *PushService) ListModules() ([]ModuleSummaryView, error) {
	list, err := s.modRepo.ListByKind(module.KindPush)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return buildModuleSummaryList(s.reg, list), nil
}

func (s *PushService) userConfigSchemaFor(moduleID string) []module.ConfigFieldSpec {
	if s.reg == nil {
		return nil
	}
	contract, ok := s.reg.GetModule(moduleID)
	if !ok {
		return nil
	}
	if ucp, ok := contract.(module.UserConfigProvider); ok {
		return ucp.UserConfigSchema()
	}
	return nil
}

func (s *PushService) ListPushModuleOptions() ([]UserPushModuleOptionDTO, error) {
	summaries, err := s.ListModules()
	if err != nil {
		return nil, err
	}
	out := make([]UserPushModuleOptionDTO, 0, len(summaries))
	for _, sum := range summaries {
		schema := s.userConfigSchemaFor(sum.ID)
		var fields []ModuleFieldView
		if len(schema) > 0 {
			fields = make([]ModuleFieldView, 0, len(schema))
			for _, spec := range schema {
				fields = append(fields, buildModuleFieldView(sum.ID, "", spec, nil))
			}
		}
		out = append(out, UserPushModuleOptionDTO{
			ModuleSummaryView: sum,
			UserConfig:        fields,
		})
	}
	return out, nil
}

func (s *PushService) ReloadAll() error {
	return reloadAllModulesCommon(s.reg, s.modRepo, s.bus, s.onReload)
}

func (s *PushService) PrepareEnv(ctx context.Context, id string) (string, error) {
	return prepareEnvCommon(ctx, s.reg, s.modRepo, s.proxySvc, s.bus, module.KindPush, id)
}

func (s *PushService) GetModuleDetail(id string) (*ModuleDetailView, error) {
	modRec, err := s.modRepo.GetByID(id)
	if err != nil || modRec.Kind != module.KindPush {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	contract, ok := s.reg.GetModule(id)
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	rows, _ := s.modRepo.GetConfigRows(id)
	return buildModuleDetailView(modRec, contract, rows, nil), nil
}

func (s *PushService) EnableModule(ctx context.Context, id string) error {
	return enableModuleCommon(ctx, s.reg, s.modRepo, s.cfgRepo, s.proxySvc, s.bus, s.onReload, module.KindPush, id)
}

func (s *PushService) DisableModule(id string) error {
	return disableModuleCommon(s.modRepo, s.bus, s.onReload, module.KindPush, id)
}

func (s *PushService) SaveConfig(id string, payload map[string]any) error {
	contract, ok := s.reg.GetPusher(id)
	if !ok {
		return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
	}
	if err := s.modRepo.SaveConfigValues(id, contract.ConfigSchema(), payload); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *PushService) TestConfig(ctx context.Context, id string, overrides map[string]any) (module.TestResult, error) {
	contract, ok := s.reg.GetPusher(id)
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

func (s *PushService) ExecuteAction(ctx context.Context, id, actionKey string, req ModuleActionRequest) (map[string]any, error) {
	return executeModuleActionCommon(ctx, s.reg, s.modRepo, s.cfgRepo, s.proxySvc, module.KindPush, id, actionKey, req)
}

func (s *PushService) SetModuleProxy(moduleID string, proxyID *uint) error {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindPush {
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

func (s *PushService) SetModuleTimeout(moduleID string, timeoutSeconds *int) error {
	modRec, err := s.modRepo.GetByID(moduleID)
	if err != nil || modRec.Kind != module.KindPush {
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

func (s *PushService) GetUserPushQuotas() UserPushQuotasDTO {
	q := UserPushQuotasDTO{
		MaxTasks:           5,
		MaxSchedules:       4,
		MinIntervalMinutes: 30,
	}
	if s.cfgRepo == nil {
		return q
	}
	m, err := s.cfgRepo.GetMap()
	if err != nil {
		return q
	}
	if n, err := strconv.Atoi(strings.TrimSpace(m["user_push_max_tasks"])); err == nil && n > 0 {
		q.MaxTasks = n
	}
	if n, err := strconv.Atoi(strings.TrimSpace(m["user_push_max_schedules"])); err == nil && n > 0 {
		q.MaxSchedules = n
	}
	if n, err := strconv.Atoi(strings.TrimSpace(m["user_push_min_interval_minutes"])); err == nil && n >= 0 {
		q.MinIntervalMinutes = n
	}
	return q
}

func (s *PushService) ListUserSourceClassificationMeta() []SourceClassificationMetaDTO {
	return ResolveSourceClassificationMeta(s.modRepo, s.clsRepo, s.cfgRepo)
}

func boolPtr(v bool) *bool {
	return &v
}

func derefBoolDefault(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

func subscriptionChannelIDs(sub model.UserPushSubscription) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(sub.Channels)+1)
	for _, ch := range sub.Channels {
		id := strings.TrimSpace(ch.PushModuleID)
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		if id := strings.TrimSpace(sub.PushModuleID); id != "" {
			out = append(out, id)
		}
	}
	return out
}

func toSubscriptionDTO(sub model.UserPushSubscription) UserPushSubscriptionDTO {
	srcIDs := make([]string, 0, len(sub.Sources))
	rules := make([]PushSourceRuleDTO, 0, len(sub.Sources))
	for _, src := range sub.Sources {
		srcIDs = append(srcIDs, src.ScraperModuleID)
		tagIDs := make([]uint, 0, len(src.Tags))
		for _, t := range src.Tags {
			tagIDs = append(tagIDs, t.TagID)
		}
		matchMode := src.TagMatchMode
		if matchMode != "all" {
			matchMode = "any"
		}
		rules = append(rules, PushSourceRuleDTO{
			ScraperModuleID:       src.ScraperModuleID,
			OverrideGlobal:        src.OverrideGlobal,
			MaxItemsOverride:      src.MaxItemsOverride,
			LookbackHoursOverride: src.LookbackHoursOverride,
			ShowTags:              boolPtr(src.ShowTags),
			ShowSummary:           boolPtr(src.ShowSummary),
			ShowAuthor:            boolPtr(src.ShowAuthor),
			UseAITitle:            src.UseAITitle,
			UseTranslatedTitle:    src.UseTranslatedTitle,
			UseAISummary:          src.UseAISummary,
			UseTranslatedSummary:  src.UseTranslatedSummary,
			CollapseLongContent:   src.CollapseLongContent,
			MaxContentLength:      src.MaxContentLength,
			MaxImageCount:         src.MaxImageCount,
			SummaryOnly:           src.SummaryOnly,
			TagMatchMode:          matchMode,
			TagIDs:                tagIDs,
		})
	}
	schedules := make([]PushScheduleDTO, 0, len(sub.Schedules))
	for _, sc := range sub.Schedules {
		schedules = append(schedules, PushScheduleDTO{
			ID:        sc.ID,
			TimeOfDay: sc.TimeOfDay,
			Frequency: sc.Frequency,
		})
	}
	themeID := ""
	if sub.ThemeID != nil {
		themeID = *sub.ThemeID
	}
	channelIDs := subscriptionChannelIDs(sub)
	primaryChannel := strings.TrimSpace(sub.PushModuleID)
	if primaryChannel == "" && len(channelIDs) > 0 {
		primaryChannel = channelIDs[0]
	}
	return UserPushSubscriptionDTO{
		ID:                   sub.ID,
		Name:                 sub.Name,
		PushModuleID:         primaryChannel,
		PushModuleIDs:        channelIDs,
		ThemeID:              themeID,
		Enabled:              sub.Enabled,
		Target:               sub.Target,
		CronExpr:             sub.CronExpr,
		Schedules:            schedules,
		DigestTitle:          sub.DigestTitle,
		MaxItems:             sub.MaxItems,
		LookbackHours:        sub.LookbackHours,
		ShowTags:             boolPtr(sub.ShowTags),
		ShowSummary:          boolPtr(sub.ShowSummary),
		ShowAuthor:           boolPtr(sub.ShowAuthor),
		UseAITitle:           sub.UseAITitle,
		UseTranslatedTitle:   sub.UseTranslatedTitle,
		UseAISummary:         sub.UseAISummary,
		UseTranslatedSummary: sub.UseTranslatedSummary,
		CollapseLongContent:  sub.CollapseLongContent,
		MaxContentLength:     sub.MaxContentLength,
		MaxImageCount:        sub.MaxImageCount,
		SourceIDs:            srcIDs,
		SourceRules:          rules,
		LastPushedAt:         sub.LastPushedAt,
	}
}

func (s *PushService) buildChannelInputs(channelIDs []string, incoming map[string]map[string]any, existing map[string]string) ([]repository.PushChannelInput, error) {
	out := make([]repository.PushChannelInput, 0, len(channelIDs))
	for _, chID := range channelIDs {
		schema := s.userConfigSchemaFor(chID)
		var rawCfg map[string]any
		if incoming != nil {
			rawCfg = incoming[chID]
		}
		prevJSON := ""
		if existing != nil {
			prevJSON = existing[chID]
		}
		cfgJSON, err := repository.NormalizeScopedConfigValues(schema, rawCfg, prevJSON)
		if err != nil {
			return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
		}
		out = append(out, repository.PushChannelInput{
			PushModuleID: chID,
			ConfigJSON:   cfgJSON,
		})
	}
	return out, nil
}

func (s *PushService) toSubscriptionDTO(sub model.UserPushSubscription) UserPushSubscriptionDTO {
	dto := toSubscriptionDTO(sub)
	chIDs := subscriptionChannelIDs(sub)
	rawByID := make(map[string]string, len(sub.Channels))
	for _, ch := range sub.Channels {
		rawByID[ch.PushModuleID] = ch.ConfigJSON
	}
	if len(chIDs) > 0 {
		chCfgs := make(map[string]map[string]any, len(chIDs))
		for _, chID := range chIDs {
			schema := s.userConfigSchemaFor(chID)
			if len(schema) == 0 {
				continue
			}
			chCfgs[chID] = repository.MaskScopedConfigJSON(schema, rawByID[chID])
		}
		if len(chCfgs) > 0 {
			dto.ChannelConfigs = chCfgs
		}
	}
	return dto
}

func (s *PushService) ListUserSubscriptions(userID uint) ([]UserPushSubscriptionDTO, error) {
	subs, err := s.pushRepo.ListByUser(userID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	out := make([]UserPushSubscriptionDTO, 0, len(subs))
	for _, sub := range subs {
		out = append(out, s.toSubscriptionDTO(sub))
	}
	return out, nil
}

func parseTimeOfDayMinutes(raw string) (int, string, error) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("invalid time format: %s", raw)
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, "", fmt.Errorf("invalid time of day: %s", raw)
	}
	norm := fmt.Sprintf("%02d:%02d", h, m)
	return h*60 + m, norm, nil
}

func (s *PushService) validateAndBuildSchedules(raw []PushScheduleDTO, quotas UserPushQuotasDTO) ([]repository.PushScheduleInput, error) {
	if quotas.MaxSchedules > 0 && len(raw) > quotas.MaxSchedules {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
			"detail": fmt.Sprintf("maximum %d schedules allowed per task", quotas.MaxSchedules),
		})
	}
	type schedPoint struct {
		mins int
		freq string
		norm string
	}
	seen := make(map[string]bool)
	points := make([]schedPoint, 0, len(raw))
	out := make([]repository.PushScheduleInput, 0, len(raw))

	for _, sc := range raw {
		mins, norm, err := parseTimeOfDayMinutes(sc.TimeOfDay)
		if err != nil {
			return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
		}
		freq := strings.ToLower(strings.TrimSpace(sc.Frequency))
		if freq == "" {
			freq = "daily"
		}
		if freq != "daily" && freq != "weekdays" && freq != "weekends" {
			return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": "invalid schedule frequency"})
		}
		key := norm + "|" + freq
		if seen[key] {
			continue
		}
		seen[key] = true
		points = append(points, schedPoint{mins: mins, freq: freq, norm: norm})
		out = append(out, repository.PushScheduleInput{
			TimeOfDay: norm,
			Frequency: freq,
		})
	}

	if quotas.MinIntervalMinutes > 0 && len(points) > 1 {
		for i := 0; i < len(points); i++ {
			for j := i + 1; j < len(points); j++ {
				if !frequenciesOverlap(points[i].freq, points[j].freq) {
					continue
				}
				diff := points[i].mins - points[j].mins
				if diff < 0 {
					diff = -diff
				}
				if 1440-diff < diff {
					diff = 1440 - diff
				}
				if diff < quotas.MinIntervalMinutes {
					return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
						"detail": fmt.Sprintf("schedule interval must be at least %d minutes", quotas.MinIntervalMinutes),
					})
				}
			}
		}
	}

	return out, nil
}

func frequenciesOverlap(a, b string) bool {
	if a == "daily" || b == "daily" {
		return true
	}
	return a == b
}

func normalizeSourceRules(dto UserPushSubscriptionDTO) []repository.PushSourceRuleInput {
	if len(dto.SourceRules) > 0 {
		seen := make(map[string]bool)
		out := make([]repository.PushSourceRuleInput, 0, len(dto.SourceRules))
		for _, r := range dto.SourceRules {
			id := strings.TrimSpace(r.ScraperModuleID)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			matchMode := strings.ToLower(strings.TrimSpace(r.TagMatchMode))
			if matchMode != "all" {
				matchMode = "any"
			}
			maxOvr := r.MaxItemsOverride
			if maxOvr < 0 {
				maxOvr = 0
			}
			lbOvr := r.LookbackHoursOverride
			if lbOvr < 0 {
				lbOvr = 0
			}
			maxLen := r.MaxContentLength
			if maxLen < 0 {
				maxLen = 0
			}
			maxImg := r.MaxImageCount
			if maxImg < 0 {
				maxImg = 0
			}
			out = append(out, repository.PushSourceRuleInput{
				ScraperModuleID:       id,
				OverrideGlobal:        r.OverrideGlobal,
				MaxItemsOverride:      maxOvr,
				LookbackHoursOverride: lbOvr,
				ShowTags:              derefBoolDefault(r.ShowTags, true),
				ShowSummary:           derefBoolDefault(r.ShowSummary, true),
				ShowAuthor:            derefBoolDefault(r.ShowAuthor, true),
				UseAITitle:            r.UseAITitle,
				UseTranslatedTitle:    r.UseTranslatedTitle,
				UseAISummary:          r.UseAISummary,
				UseTranslatedSummary:  r.UseTranslatedSummary,
				CollapseLongContent:   r.CollapseLongContent,
				MaxContentLength:      maxLen,
				MaxImageCount:         maxImg,
				SummaryOnly:           r.SummaryOnly,
				TagMatchMode:          matchMode,
				TagIDs:                dedupUintSlice(r.TagIDs),
			})
		}
		return out
	}

	seen := make(map[string]bool)
	out := make([]repository.PushSourceRuleInput, 0, len(dto.SourceIDs))
	for _, id := range dto.SourceIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, repository.PushSourceRuleInput{
			ScraperModuleID:  id,
			MaxContentLength: 200,
			MaxImageCount:    3,
			ShowTags:         true,
			ShowSummary:      true,
			ShowAuthor:       true,
			TagMatchMode:     "any",
		})
	}
	return out
}

func normalizePushModuleIDs(dto UserPushSubscriptionDTO) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(dto.PushModuleIDs)+1)
	if len(dto.PushModuleIDs) > 0 {
		for _, raw := range dto.PushModuleIDs {
			id := strings.TrimSpace(raw)
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
		return out
	}
	if id := strings.TrimSpace(dto.PushModuleID); id != "" {
		out = append(out, id)
	}
	return out
}

func dedupUintSlice(in []uint) []uint {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[uint]bool, len(in))
	out := make([]uint, 0, len(in))
	for _, v := range in {
		if v == 0 || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func (s *PushService) buildSubscriptionModel(userID uint, dto UserPushSubscriptionDTO) (*model.UserPushSubscription, []string, []repository.PushScheduleInput, []repository.PushSourceRuleInput, error) {
	channelIDs := normalizePushModuleIDs(dto)
	if len(channelIDs) == 0 {
		return nil, nil, nil, nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
			"detail": "at least one push channel is required",
		})
	}
	for _, chID := range channelIDs {
		modRec, err := s.modRepo.GetByID(chID)
		if err != nil || modRec.Kind != module.KindPush {
			return nil, nil, nil, nil, common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
		}
	}

	isAdmin, allowedSet := s.resolveUserAllowedModules(userID)
	if !isAdmin {
		for _, id := range dto.SourceIDs {
			modID := strings.TrimSpace(id)
			if modID != "" && !allowedSet[modID] {
				return nil, nil, nil, nil, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
			}
		}
		for _, src := range dto.SourceRules {
			modID := strings.TrimSpace(src.ScraperModuleID)
			if modID != "" && !allowedSet[modID] {
				return nil, nil, nil, nil, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
			}
		}
	}

	quotas := s.GetUserPushQuotas()
	schedules, err := s.validateAndBuildSchedules(dto.Schedules, quotas)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	cronExpr := strings.TrimSpace(dto.CronExpr)
	if len(schedules) == 0 {
		if cronExpr == "" {
			schedules = []repository.PushScheduleInput{{TimeOfDay: "08:00", Frequency: "daily"}}
		} else if err := scheduler.ValidateCron(cronExpr); err != nil {
			return nil, nil, nil, nil, common.NewAPIError(http.StatusBadRequest, common.ErrScheduleCronInvalid)
		}
	} else {
		cronExpr = ""
	}

	maxItems := dto.MaxItems
	if maxItems <= 0 {
		maxItems = 25
	}
	lookbackHours := dto.LookbackHours
	if lookbackHours <= 0 {
		lookbackHours = 24
	}
	name := strings.TrimSpace(dto.Name)
	digestTitle := strings.TrimSpace(dto.DigestTitle)
	if name == "" {
		if digestTitle != "" {
			name = digestTitle
		} else {
			name = "Daily Digest"
		}
	}
	var themePtr *string
	if trimmedTheme := strings.TrimSpace(dto.ThemeID); trimmedTheme != "" {
		themePtr = &trimmedTheme
	}

	maxContentLen := dto.MaxContentLength
	if maxContentLen < 0 {
		maxContentLen = 0
	}
	maxImageCount := dto.MaxImageCount
	if maxImageCount < 0 {
		maxImageCount = 0
	}

	sub := &model.UserPushSubscription{
		ID:                   dto.ID,
		UserID:               userID,
		Name:                 name,
		PushModuleID:         channelIDs[0],
		ThemeID:              themePtr,
		Enabled:              dto.Enabled,
		Target:               strings.TrimSpace(dto.Target),
		CronExpr:             cronExpr,
		DigestTitle:          digestTitle,
		MaxItems:             maxItems,
		LookbackHours:        lookbackHours,
		ShowTags:             derefBoolDefault(dto.ShowTags, true),
		ShowSummary:          derefBoolDefault(dto.ShowSummary, true),
		ShowAuthor:           derefBoolDefault(dto.ShowAuthor, true),
		UseAITitle:           dto.UseAITitle,
		UseTranslatedTitle:   dto.UseTranslatedTitle,
		UseAISummary:         dto.UseAISummary,
		UseTranslatedSummary: dto.UseTranslatedSummary,
		CollapseLongContent:  dto.CollapseLongContent,
		MaxContentLength:     maxContentLen,
		MaxImageCount:        maxImageCount,
	}
	sourceRules := normalizeSourceRules(dto)
	return sub, channelIDs, schedules, sourceRules, nil
}

func (s *PushService) UpsertUserSubscription(userID uint, dto UserPushSubscriptionDTO) (UserPushSubscriptionDTO, error) {
	if dto.ID > 0 {
		return s.UpdateUserSubscription(userID, dto.ID, dto)
	}
	quotas := s.GetUserPushQuotas()
	if quotas.MaxTasks > 0 {
		if count, err := s.pushRepo.CountByUser(userID); err == nil && int(count) >= quotas.MaxTasks {
			return UserPushSubscriptionDTO{}, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
				"detail": fmt.Sprintf("maximum %d push tasks allowed per user", quotas.MaxTasks),
			})
		}
	}

	sub, channelIDs, schedules, sourceRules, err := s.buildSubscriptionModel(userID, dto)
	if err != nil {
		return UserPushSubscriptionDTO{}, err
	}
	channels, err := s.buildChannelInputs(channelIDs, dto.ChannelConfigs, nil)
	if err != nil {
		return UserPushSubscriptionDTO{}, err
	}
	if err := s.pushRepo.CreateSubscription(sub, channels, schedules, sourceRules); err != nil {
		return UserPushSubscriptionDTO{}, common.SanitizeDBError(err)
	}
	if s.onReload != nil {
		s.onReload()
	}

	fresh, err := s.pushRepo.GetByID(sub.ID)
	if err != nil {
		return dto, nil
	}
	return s.toSubscriptionDTO(*fresh), nil
}

func (s *PushService) UpdateUserSubscription(userID, subID uint, dto UserPushSubscriptionDTO) (UserPushSubscriptionDTO, error) {
	dto.ID = subID
	sub, channelIDs, schedules, sourceRules, err := s.buildSubscriptionModel(userID, dto)
	if err != nil {
		return UserPushSubscriptionDTO{}, err
	}
	existingCfg := make(map[string]string)
	if existing, exErr := s.pushRepo.GetByIDAndUser(userID, subID); exErr == nil && existing != nil {
		for _, ch := range existing.Channels {
			existingCfg[ch.PushModuleID] = ch.ConfigJSON
		}
	}
	channels, err := s.buildChannelInputs(channelIDs, dto.ChannelConfigs, existingCfg)
	if err != nil {
		return UserPushSubscriptionDTO{}, err
	}
	if err := s.pushRepo.UpdateSubscription(userID, sub, channels, schedules, sourceRules); err != nil {
		return UserPushSubscriptionDTO{}, common.SanitizeDBError(err)
	}
	if s.onReload != nil {
		s.onReload()
	}
	fresh, err := s.pushRepo.GetByIDAndUser(userID, subID)
	if err != nil {
		return dto, nil
	}
	return s.toSubscriptionDTO(*fresh), nil
}

func (s *PushService) DeleteUserSubscription(userID, subID uint) error {
	if err := s.pushRepo.DeleteSubscription(userID, subID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.onReload != nil {
		s.onReload()
	}
	return nil
}

func (s *PushService) ExecuteUserSubscription(ctx context.Context, subID uint) error {
	sub, err := s.pushRepo.GetByID(subID)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrSubscriptionNotFound)
	}
	user, err := s.userRepo.FindByID(sub.UserID)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrAuthUserNotFound)
	}
	return s.deliverSubscription(ctx, user, sub)
}

func (s *PushService) RunUserSubscriptionByUser(ctx context.Context, user *model.User, subID uint) error {
	sub, err := s.pushRepo.GetByIDAndUser(user.ID, subID)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrSubscriptionNotFound)
	}
	return s.deliverSubscription(ctx, user, sub)
}

func (s *PushService) TestUserSubscription(ctx context.Context, user *model.User, req UserPushSubscriptionDTO) (int, error) {
	var sub *model.UserPushSubscription
	if req.ID > 0 {
		if existing, err := s.pushRepo.GetByIDAndUser(user.ID, req.ID); err == nil {
			sub = existing
		}
	}
	if sub == nil {
		sub = &model.UserPushSubscription{
			UserID:        user.ID,
			PushModuleID:  req.PushModuleID,
			MaxItems:      20,
			LookbackHours: 48,
			ShowTags:      true,
			ShowSummary:   true,
			ShowAuthor:    true,
			DigestTitle:   "Daily Digest",
		}
	}
	existingCfg := make(map[string]string)
	if sub != nil {
		for _, ch := range sub.Channels {
			existingCfg[ch.PushModuleID] = ch.ConfigJSON
		}
	}
	if chIDs := normalizePushModuleIDs(req); len(chIDs) > 0 {
		sub.PushModuleID = chIDs[0]
		sub.Channels = make([]model.UserPushChannel, 0, len(chIDs))
		for _, cid := range chIDs {
			cfgJSON := existingCfg[cid]
			if req.ChannelConfigs != nil {
				if rawCfg, hasCfg := req.ChannelConfigs[cid]; hasCfg {
					if mergedJSON, mErr := repository.NormalizeScopedConfigValues(s.userConfigSchemaFor(cid), rawCfg, existingCfg[cid]); mErr == nil {
						cfgJSON = mergedJSON
					}
				}
			}
			sub.Channels = append(sub.Channels, model.UserPushChannel{
				SubscriptionID: sub.ID,
				PushModuleID:   cid,
				ConfigJSON:     cfgJSON,
			})
		}
	}
	if strings.TrimSpace(req.Target) != "" {
		sub.Target = strings.TrimSpace(req.Target)
	}
	if strings.TrimSpace(req.DigestTitle) != "" {
		sub.DigestTitle = strings.TrimSpace(req.DigestTitle)
	}
	if req.MaxItems > 0 {
		sub.MaxItems = req.MaxItems
	}
	if req.LookbackHours > 0 {
		sub.LookbackHours = req.LookbackHours
	}
	if strings.TrimSpace(req.ThemeID) != "" {
		tid := strings.TrimSpace(req.ThemeID)
		sub.ThemeID = &tid
	}
	if req.ShowTags != nil {
		sub.ShowTags = *req.ShowTags
	}
	if req.ShowSummary != nil {
		sub.ShowSummary = *req.ShowSummary
	}
	if req.ShowAuthor != nil {
		sub.ShowAuthor = *req.ShowAuthor
	}
	sub.UseAITitle = req.UseAITitle
	sub.UseTranslatedTitle = req.UseTranslatedTitle
	sub.UseAISummary = req.UseAISummary
	sub.UseTranslatedSummary = req.UseTranslatedSummary
	sub.CollapseLongContent = req.CollapseLongContent
	if req.MaxContentLength >= 0 {
		sub.MaxContentLength = req.MaxContentLength
	}
	if req.MaxImageCount >= 0 {
		sub.MaxImageCount = req.MaxImageCount
	}
	rules := normalizeSourceRules(req)
	isAdmin, allowedSet := s.resolveUserAllowedModules(user.ID)
	if !isAdmin {
		for _, id := range req.SourceIDs {
			modID := strings.TrimSpace(id)
			if modID != "" && !allowedSet[modID] {
				return 0, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
			}
		}
		for _, r := range rules {
			modID := strings.TrimSpace(r.ScraperModuleID)
			if modID != "" && !allowedSet[modID] {
				return 0, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
			}
		}
	}
	if len(rules) > 0 || req.SourceRules != nil || req.SourceIDs != nil {
		sub.Sources = make([]model.UserPushSource, 0, len(rules))
		for _, r := range rules {
			var tags []model.UserPushSourceTag
			for _, tid := range r.TagIDs {
				tags = append(tags, model.UserPushSourceTag{
					ScraperModuleID: r.ScraperModuleID,
					TagID:           tid,
				})
			}
			sub.Sources = append(sub.Sources, model.UserPushSource{
				ScraperModuleID:       r.ScraperModuleID,
				OverrideGlobal:        r.OverrideGlobal,
				MaxItemsOverride:      r.MaxItemsOverride,
				LookbackHoursOverride: r.LookbackHoursOverride,
				ShowTags:              r.ShowTags,
				ShowSummary:           r.ShowSummary,
				ShowAuthor:            r.ShowAuthor,
				UseAITitle:            r.UseAITitle,
				UseTranslatedTitle:    r.UseTranslatedTitle,
				UseAISummary:          r.UseAISummary,
				UseTranslatedSummary:  r.UseTranslatedSummary,
				CollapseLongContent:   r.CollapseLongContent,
				MaxContentLength:      r.MaxContentLength,
				MaxImageCount:         r.MaxImageCount,
				SummaryOnly:           r.SummaryOnly,
				TagMatchMode:          r.TagMatchMode,
				Tags:                  tags,
			})
		}
	}
	if err := s.deliverSubscription(ctx, user, sub); err != nil {
		return 0, err
	}
	return sub.MaxItems, nil
}

func (s *PushService) deliverSubscription(ctx context.Context, user *model.User, sub *model.UserPushSubscription) error {
	channelIDs := subscriptionChannelIDs(*sub)
	if len(channelIDs) == 0 {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": "no push channels configured"})
	}

	defaultLookback := sub.LookbackHours
	if defaultLookback <= 0 {
		defaultLookback = 24
	}
	defaultMaxItems := sub.MaxItems
	if defaultMaxItems <= 0 {
		defaultMaxItems = 25
	}

	type articleEntry struct {
		result              model.ScraperResult
		summaryOnly         bool
		showTags            bool
		showSummary         bool
		showAuthor          bool
		useAITitle          bool
		useTransTitle       bool
		useAISummary        bool
		useTransSummary     bool
		collapseLongContent bool
		maxContentLength    int
		maxImageCount       int
	}
	var merged []articleEntry
	seenID := make(map[uint]bool)

	isAdmin, allowedSet := s.resolveUserAllowedModules(user.ID)
	if len(sub.Sources) == 0 {
		since := time.Now().UTC().Add(-time.Duration(defaultLookback) * time.Hour)
		results, err := s.scraperRepo.QuerySince(since, defaultMaxItems, nil)
		if err != nil {
			return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
		for _, r := range results {
			if !isAdmin && !allowedSet[r.ModuleID] {
				continue
			}
			if !seenID[r.ID] {
				seenID[r.ID] = true
				merged = append(merged, articleEntry{
					result:              r,
					summaryOnly:         false,
					showTags:            sub.ShowTags,
					showSummary:         sub.ShowSummary,
					showAuthor:          sub.ShowAuthor,
					useAITitle:          sub.UseAITitle,
					useTransTitle:       sub.UseTranslatedTitle,
					useAISummary:        sub.UseAISummary,
					useTransSummary:     sub.UseTranslatedSummary,
					collapseLongContent: sub.CollapseLongContent,
					maxContentLength:    sub.MaxContentLength,
					maxImageCount:       sub.MaxImageCount,
				})
			}
		}
	} else {
		for _, src := range sub.Sources {
			if !isAdmin && !allowedSet[src.ScraperModuleID] {
				continue
			}
			lb := defaultLookback
			lim := defaultMaxItems
			showTags := sub.ShowTags
			showSummary := sub.ShowSummary
			showAuthor := sub.ShowAuthor
			useAITitle := sub.UseAITitle
			useTransTitle := sub.UseTranslatedTitle
			useAISummary := sub.UseAISummary
			useTransSummary := sub.UseTranslatedSummary
			collapseLong := sub.CollapseLongContent
			maxContentLen := sub.MaxContentLength
			maxImageCount := sub.MaxImageCount
			if src.OverrideGlobal {
				if src.LookbackHoursOverride > 0 {
					lb = src.LookbackHoursOverride
				}
				if src.MaxItemsOverride > 0 {
					lim = src.MaxItemsOverride
				}
				showTags = src.ShowTags
				showSummary = src.ShowSummary
				showAuthor = src.ShowAuthor
				useAITitle = src.UseAITitle
				useTransTitle = src.UseTranslatedTitle
				useAISummary = src.UseAISummary
				useTransSummary = src.UseTranslatedSummary
				collapseLong = src.CollapseLongContent
				maxContentLen = src.MaxContentLength
				maxImageCount = src.MaxImageCount
			}
			tagIDs := make([]uint, 0, len(src.Tags))
			for _, t := range src.Tags {
				tagIDs = append(tagIDs, t.TagID)
			}
			since := time.Now().UTC().Add(-time.Duration(lb) * time.Hour)
			rows, err := s.scraperRepo.QueryForPushSource(since, lim, src.ScraperModuleID, tagIDs, src.TagMatchMode)
			if err != nil {
				return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
			}
			for _, r := range rows {
				if !seenID[r.ID] {
					seenID[r.ID] = true
					merged = append(merged, articleEntry{
						result:              r,
						summaryOnly:         src.SummaryOnly,
						showTags:            showTags,
						showSummary:         showSummary,
						showAuthor:          showAuthor,
						useAITitle:          useAITitle,
						useTransTitle:       useTransTitle,
						useAISummary:        useAISummary,
						useTransSummary:     useTransSummary,
						collapseLongContent: collapseLong,
						maxContentLength:    maxContentLen,
						maxImageCount:       maxImageCount,
					})
				}
			}
		}
	}

	sort.Slice(merged, func(i, j int) bool {
		if !merged[i].result.DatetimeReleased.Equal(merged[j].result.DatetimeReleased) {
			return merged[i].result.DatetimeReleased.After(merged[j].result.DatetimeReleased)
		}
		return merged[i].result.ID > merged[j].result.ID
	})
	if len(merged) > defaultMaxItems {
		merged = merged[:defaultMaxItems]
	}

	articles := make([]mailer.DigestArticle, 0, len(merged))
	for _, entry := range merged {
		articles = append(articles, toDigestArticleWithCollapse(
			entry.result,
			entry.summaryOnly,
			entry.showTags,
			entry.showSummary,
			entry.showAuthor,
			entry.useAITitle,
			entry.useTransTitle,
			entry.useAISummary,
			entry.useTransSummary,
			entry.collapseLongContent,
			entry.maxContentLength,
			entry.maxImageCount,
		))
	}

	sysMap, _ := s.cfgRepo.GetMap()
	title := strings.TrimSpace(sub.DigestTitle)
	if title == "" {
		title = "Daily Digest"
	}

	themeID := ""
	if sub.ThemeID != nil {
		themeID = strings.TrimSpace(*sub.ThemeID)
	}
	var rendered *module.RenderedPush
	if s.themeSvc != nil {
		siteName := sysMap["server_name"]
		resolvedThemeID, r, rErr := s.themeSvc.RenderPushDigest(themeID, siteName, title, articles)
		if rErr == nil && r != nil {
			themeID = resolvedThemeID
			rendered = r
		}
	}

	uid := user.ID
	successCount := 0
	var firstErr error
	var deliveryErrors []string

	channelCfgByID := make(map[string]string, len(sub.Channels))
	for _, ch := range sub.Channels {
		channelCfgByID[ch.PushModuleID] = ch.ConfigJSON
	}
	userEmail := ""
	if user.Email != nil {
		userEmail = strings.TrimSpace(*user.Email)
	}
	userCtx := &module.PushUserContext{
		ID:       user.ID,
		Username: user.Username,
		Email:    userEmail,
	}

	for _, chID := range channelIDs {
		contract, ok := s.reg.GetPusher(chID)
		if !ok {
			if len(channelIDs) == 1 {
				return common.NewAPIError(http.StatusNotFound, common.ErrModuleNotFound)
			}
			deliveryErrors = append(deliveryErrors, fmt.Sprintf("%s: module not found", chID))
			continue
		}
		modRec, err := s.modRepo.GetByID(chID)
		if err != nil || !modRec.Enabled {
			if len(channelIDs) == 1 {
				return common.NewAPIError(http.StatusBadRequest, common.ErrModuleNotEnabled)
			}
			deliveryErrors = append(deliveryErrors, fmt.Sprintf("%s: module not enabled", chID))
			continue
		}
		if meta := contract.Meta(); meta.Source == module.SourceExternal && meta.EntryDir != "" {
			if !modRec.EnvReady || !runtime.DefaultManager().IsEnvReady(meta.Runtime, meta.EntryDir) {
				if _, prepErr := s.PrepareEnv(ctx, chID); prepErr != nil {
					if firstErr == nil {
						firstErr = prepErr
					}
					deliveryErrors = append(deliveryErrors, fmt.Sprintf("%s: %s", chID, prepErr.Error()))
					continue
				}
			}
		}

		userSchema := s.userConfigSchemaFor(chID)
		userCfgMap := repository.DecodeScopedConfigJSON(userSchema, channelCfgByID[chID])
		applyUserConfigDefaults(userSchema, userCfgMap, userCtx, sub.Target)
		chTarget := resolvePushTarget(userSchema, userCfgMap, sub.Target)
		logRecipient := resolveLogRecipient(userSchema, userCfgMap, chTarget, user.Username, chID)

		rows, _ := s.modRepo.GetConfigRows(chID)
		acc := repository.NewDBConfigAccessor(contract.ConfigSchema(), rows, sysMap)
		payload := module.PushPayload{
			Title:      title,
			Recipient:  chTarget,
			ThemeID:    themeID,
			Articles:   articles,
			Rendered:   rendered,
			UserConfig: userCfgMap,
			User:       userCtx,
		}
		pushCtx, cancelPush := applyModuleRuntimeContext(ctx, s.cfgRepo, s.proxySvc, modRec)

		err = contract.Push(pushCtx, "user_digest", acc, payload)
		cancelPush()
		if err != nil {
			_ = s.pushRepo.CreateDeliveryLog(&model.PushDeliveryLog{
				UserID:       &uid,
				PushModuleID: chID,
				Recipient:    logRecipient,
				Status:       "failed",
				ItemCount:    len(articles),
				ErrorCode:    common.ErrPushDeliveryFailed,
				Details:      err.Error(),
			})
			if s.bus != nil {
				s.bus.Emit(model.EventLevelWarning, model.EventCategoryPush, "event.push.failed", map[string]any{
					"module":    chID,
					"recipient": logRecipient,
				}, map[string]any{"error": err.Error()}, "user", user.Username)
			}
			deliveryErrors = append(deliveryErrors, fmt.Sprintf("%s: %s", chID, err.Error()))
			continue
		}

		successCount++
		_ = s.pushRepo.CreateDeliveryLog(&model.PushDeliveryLog{
			UserID:       &uid,
			PushModuleID: chID,
			Recipient:    logRecipient,
			Status:       "success",
			ItemCount:    len(articles),
		})
		if s.bus != nil {
			s.bus.Emit(model.EventLevelNormal, model.EventCategoryPush, "event.push.delivered", map[string]any{
				"module":    chID,
				"recipient": logRecipient,
			}, map[string]any{"item_count": len(articles)}, "user", user.Username)
		}
	}

	if successCount > 0 && sub.ID > 0 {
		_ = s.pushRepo.MarkPushed(sub.ID)
	}
	if len(deliveryErrors) > 0 {
		if firstErr != nil && successCount == 0 && len(channelIDs) == 1 {
			return firstErr
		}
		return common.NewAPIError(http.StatusBadGateway, common.ErrPushDeliveryFailed, map[string]any{
			"detail": strings.Join(deliveryErrors, "; "),
		})
	}
	return nil
}

func (s *PushService) ListDeliveryLogs(limit int) ([]model.PushDeliveryLog, error) {
	logs, err := s.pushRepo.ListDeliveryLogs(limit)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return logs, nil
}

func (s *PushService) ListUserDeliveryLogs(userID uint, limit int) ([]model.PushDeliveryLog, error) {
	logs, err := s.pushRepo.ListDeliveryLogsByUser(userID, limit)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return logs, nil
}

func applyUserConfigDefaults(schema []module.ConfigFieldSpec, userCfg map[string]any, userCtx *module.PushUserContext, legacyTarget string) {
	if userCfg == nil || userCtx == nil {
		return
	}
	legacyTarget = strings.TrimSpace(legacyTarget)
	for _, spec := range schema {
		if spec.DefaultFrom == "" {
			continue
		}
		cur := ""
		if v, ok := userCfg[spec.Key]; ok && v != nil {
			cur = strings.TrimSpace(fmt.Sprintf("%v", v))
		}
		if cur != "" {
			continue
		}
		switch spec.DefaultFrom {
		case "user_email":
			if legacyTarget != "" && strings.Contains(legacyTarget, "@") {
				userCfg[spec.Key] = legacyTarget
			} else if userCtx.Email != "" {
				userCfg[spec.Key] = userCtx.Email
			}
		case "user_name":
			if userCtx.Username != "" {
				userCfg[spec.Key] = userCtx.Username
			}
		}
	}
}

func resolvePushTarget(schema []module.ConfigFieldSpec, userCfg map[string]any, legacyTarget string) string {
	if userCfg != nil {
		if v, ok := userCfg["recipient"]; ok && v != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" {
				return s
			}
		}
	}
	if len(schema) == 0 {
		return strings.TrimSpace(legacyTarget)
	}
	return ""
}

func resolveLogRecipient(schema []module.ConfigFieldSpec, userCfg map[string]any, chTarget, username, chID string) string {
	secretKeys := make(map[string]bool, len(schema))
	for _, spec := range schema {
		if spec.Secret || spec.Type == "password" {
			secretKeys[spec.Key] = true
		}
	}
	if chTarget != "" && !secretKeys["recipient"] {
		return chTarget
	}
	for _, key := range []string{"chat_id", "target_id"} {
		if secretKeys[key] || userCfg == nil {
			continue
		}
		if v, ok := userCfg[key]; ok && v != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" {
				return s
			}
		}
	}
	if strings.TrimSpace(username) != "" {
		return strings.TrimSpace(username) + " (" + chID + ")"
	}
	return chID
}

func toDigestArticle(r model.ScraperResult, summaryOnly bool) mailer.DigestArticle {
	return toDigestArticleWithDisplay(r, summaryOnly, true, true, true, false, false, false, false)
}

func toDigestArticleWithDisplay(r model.ScraperResult, summaryOnly, showTags, showSummary, showAuthor, useAITitle, useTransTitle, useAISummary, useTransSummary bool) mailer.DigestArticle {
	return toDigestArticleWithCollapse(r, summaryOnly, showTags, showSummary, showAuthor, useAITitle, useTransTitle, useAISummary, useTransSummary, false, 200, 3)
}

var (
	digestMdImgRe   = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)`)
	digestHTMLImgRe = regexp.MustCompile(`(?i)<img[^>]+src\s*=\s*['"]([^'"]+)['"]`)
	digestHTMLTagRe = regexp.MustCompile(`<[^>]+>`)
)

func countResultImages(content string, atts []model.ScraperResultAttachment) int {
	seen := make(map[string]bool)
	for _, m := range digestMdImgRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 && strings.TrimSpace(m[1]) != "" {
			seen[strings.TrimSpace(m[1])] = true
		}
	}
	for _, m := range digestHTMLImgRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 && strings.TrimSpace(m[1]) != "" {
			seen[strings.TrimSpace(m[1])] = true
		}
	}
	for _, att := range atts {
		if att.MediaType == "" || strings.EqualFold(att.MediaType, "image") {
			if u := strings.TrimSpace(att.OriginalURL); u != "" {
				seen[u] = true
			}
		}
	}
	return len(seen)
}

func stripPlainBody(raw string) string {
	s := digestMdImgRe.ReplaceAllString(raw, "")
	s = digestHTMLTagRe.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func truncateRunesDigest(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return strings.TrimSpace(string(runes[:maxLen])) + "..."
}

func toDigestArticleWithCollapse(
	r model.ScraperResult,
	summaryOnly, showTags, showSummary, showAuthor, useAITitle, useTransTitle, useAISummary, useTransSummary bool,
	collapseLongContent bool, maxContentLength, maxImageCount int,
) mailer.DigestArticle {
	var tags []string
	if showTags {
		tags = make([]string, 0, len(r.ResultTags)*2)
		seenTag := make(map[string]bool)
		appendTagUnique := func(v string) {
			v = strings.TrimSpace(v)
			if v == "" || seenTag[v] {
				return
			}
			seenTag[v] = true
			tags = append(tags, v)
		}
		for _, rt := range r.ResultTags {
			if rt.Tag != nil && rt.Tag.Name != "" {
				appendTagUnique(rt.Tag.Name)
			}
			for _, kw := range repository.ExtractResultTagKeywords(rt) {
				appendTagUnique(kw)
			}
		}
	}
	resolved := ResolveArticleDisplay(r, useAITitle, useTransTitle, useAISummary, useTransSummary)
	content := resolved.Content
	if summaryOnly {
		content = ""
	}
	summary := resolved.Summary
	if !showSummary && !resolved.ShowSummaryBeforeContent && !summaryOnly {
		summary = ""
	}
	author := ""
	if showAuthor {
		author = r.Author
	}
	imgCount := 0
	bodyCollapsed := false
	collapsedPreview := ""
	if !summaryOnly {
		imgCount = countResultImages(content, r.Attachments)
		if collapseLongContent {
			plain := stripPlainBody(content)
			textLen := utf8.RuneCountInString(plain)
			exceedsLen := maxContentLength > 0 && textLen > maxContentLength
			exceedsImg := maxImageCount > 0 && imgCount > maxImageCount
			if exceedsLen || exceedsImg {
				bodyCollapsed = true
				previewLimit := maxContentLength
				if previewLimit <= 0 {
					previewLimit = 200
				}
				collapsedPreview = truncateRunesDigest(plain, previewLimit)
			}
		}
	}
	return mailer.DigestArticle{
		Title:                    resolved.Title,
		Summary:                  summary,
		Content:                  content,
		SourceName:               r.Source,
		Author:                   author,
		ExternalURL:              r.FromURL,
		PublishedAt:              r.DatetimeReleased.Format("2006-01-02 15:04"),
		SummaryOnly:              summaryOnly,
		ShowSummaryBeforeContent: resolved.ShowSummaryBeforeContent,
		Tags:                     tags,
		CollapseLongContent:      collapseLongContent,
		MaxContentLength:         maxContentLength,
		MaxImageCount:            maxImageCount,
		ImageCount:               imgCount,
		BodyCollapsed:            bodyCollapsed,
		CollapsedPreview:         collapsedPreview,
	}
}
