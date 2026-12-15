package service

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/theme"
)

type ThemeFieldView struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	Value       any      `json:"value"`
	Description string   `json:"description"`
	Hint        string   `json:"hint,omitempty"`
	Options     []string `json:"options,omitempty"`
	SortOrder   int      `json:"sort_order"`
}

type ThemeSummaryView struct {
	ID                 string   `json:"theme_id"`
	Kind               string   `json:"kind"`
	Source             string   `json:"source"`
	Name               string   `json:"name"`
	Description        string   `json:"description"`
	Version            string   `json:"version"`
	Author             string   `json:"author"`
	Entry              string   `json:"entry,omitempty"`
	PreviewURL         string   `json:"preview_url,omitempty"`
	Formats            []string `json:"formats,omitempty"`
	CompatibleChannels []string `json:"compatible_channels,omitempty"`
	OwnsControls       bool     `json:"owns_controls,omitempty"`
	HasConfig          bool     `json:"has_config"`
	Enabled            bool     `json:"enabled"`
	IsDefault          bool     `json:"is_default"`
}

type ThemeDetailView struct {
	ThemeSummaryView
	Config []ThemeFieldView `json:"config"`
}

type ThemeService struct {
	reg      *theme.Registry
	renderer *theme.PushRenderer
	repo     *repository.ThemeRepository
	cfgRepo  *repository.ConfigRepository
	bus      *event.Bus
}

func NewThemeService(
	reg *theme.Registry,
	repo *repository.ThemeRepository,
	cfgRepo *repository.ConfigRepository,
	bus *event.Bus,
) *ThemeService {
	return &ThemeService{
		reg:      reg,
		renderer: theme.NewPushRenderer(reg),
		repo:     repo,
		cfgRepo:  cfgRepo,
		bus:      bus,
	}
}

func (s *ThemeService) Registry() *theme.Registry {
	return s.reg
}

func (s *ThemeService) SyncAllThemes() error {
	if err := s.reg.ReloadAll(); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrOperationFailed)
	}
	builtinIDs := make(map[string]bool)
	externalIDs := make(map[string]bool)
	for _, desc := range s.reg.List("") {
		if desc.Source == model.ThemeSourceBuiltin {
			builtinIDs[desc.ID] = true
		} else if desc.Source == model.ThemeSourceExternal {
			externalIDs[desc.ID] = true
		}
		if err := s.repo.SyncTheme(desc); err != nil {
			return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
	}
	_ = s.repo.RemoveMissingBuiltinThemes(builtinIDs)
	_ = s.repo.RemoveMissingExternalThemes(externalIDs)
	if s.cfgRepo != nil {
		if cur, err := s.cfgRepo.Get("newspaper_theme"); err == nil && strings.TrimSpace(cur) != "" {
			if _, ok := s.reg.Get(strings.TrimSpace(cur)); !ok {
				_ = s.cfgRepo.Set("newspaper_theme", "classic")
			}
		}
	}
	return nil
}

func (s *ThemeService) ListThemes(kind string, onlyEnabled bool) ([]ThemeSummaryView, error) {
	rows, err := s.repo.ListByKind(kind, onlyEnabled)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	out := make([]ThemeSummaryView, 0, len(rows))
	for _, row := range rows {
		desc, ok := s.reg.Get(row.ID)
		if !ok {
			continue
		}
		channels, _ := s.repo.ListCompatibleChannels(row.ID)
		previewURL := ""
		if desc.PreviewPath != "" && desc.Source == model.ThemeSourceExternal && desc.Kind == model.ThemeKindNewspaper {
			previewURL = "/themes/newspaper/" + desc.ID + "/" + strings.TrimPrefix(desc.PreviewPath, "/")
		}
		out = append(out, ThemeSummaryView{
			ID:                 row.ID,
			Kind:               row.Kind,
			Source:             row.Source,
			Name:               row.NameKey,
			Description:        row.DescriptionKey,
			Version:            row.Version,
			Author:             row.Author,
			Entry:              desc.Entry,
			PreviewURL:         previewURL,
			Formats:            desc.Formats,
			CompatibleChannels: channels,
			OwnsControls:       desc.OwnsControls,
			HasConfig:          len(desc.Configs) > 0,
			Enabled:            row.Enabled,
			IsDefault:          row.IsDefault,
		})
	}
	return out, nil
}

func (s *ThemeService) GetThemeDetail(id string) (*ThemeDetailView, error) {
	row, err := s.repo.GetByID(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	desc, ok := s.reg.Get(id)
	if !ok {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	valMap, _ := s.repo.GetConfigMap(id)
	channels, _ := s.repo.ListCompatibleChannels(id)

	fields := make([]ThemeFieldView, 0, len(desc.Configs))
	for _, spec := range desc.Configs {
		rawVal, exists := valMap[spec.Key]
		if !exists {
			rawVal = spec.DefaultValue
		}
		var val any = rawVal
		if spec.Type == "bool" || spec.Type == "boolean" {
			val = rawVal == "true" || rawVal == "1"
		}
		fields = append(fields, ThemeFieldView{
			Key:         spec.Key,
			Type:        spec.Type,
			Value:       val,
			Description: fmt.Sprintf("theme.%s.config.%s.desc", id, spec.Key),
			Hint:        fmt.Sprintf("theme.%s.config.%s.hint", id, spec.Key),
			Options:     spec.Options,
			SortOrder:   spec.SortOrder,
		})
	}

	return &ThemeDetailView{
		ThemeSummaryView: ThemeSummaryView{
			ID:                 row.ID,
			Kind:               row.Kind,
			Source:             row.Source,
			Name:               row.NameKey,
			Description:        row.DescriptionKey,
			Version:            row.Version,
			Author:             row.Author,
			Entry:              desc.Entry,
			Formats:            desc.Formats,
			CompatibleChannels: channels,
			OwnsControls:       desc.OwnsControls,
			HasConfig:          len(desc.Configs) > 0,
			Enabled:            row.Enabled,
			IsDefault:          row.IsDefault,
		},
		Config: fields,
	}, nil
}

func (s *ThemeService) SaveThemeConfig(id string, values map[string]any) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if err := s.repo.SaveConfigValues(id, values); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ThemeService) SetThemeEnabled(id string, enabled bool) error {
	row, err := s.repo.GetByID(id)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if !enabled && row.IsDefault {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := s.repo.SetEnabled(id, enabled); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *ThemeService) SetDefaultTheme(kind, id string) error {
	row, err := s.repo.GetByID(id)
	if err != nil || row.Kind != kind {
		return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if err := s.repo.SetDefault(kind, id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if kind == model.ThemeKindNewspaper && s.cfgRepo != nil {
		_ = s.cfgRepo.Set("newspaper_theme", id)
	}
	return nil
}

func (s *ThemeService) GetThemeConfigAnyMap(themeID string) map[string]any {
	raw, err := s.repo.GetConfigMap(themeID)
	if err != nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(raw))
	for k, v := range raw {
		out[k] = v
	}
	return out
}

func (s *ThemeService) RenderPushDigest(themeID, siteName, digestTitle string, articles []mailer.DigestArticle) (string, *module.RenderedPush, error) {
	resolvedID := strings.TrimSpace(themeID)
	if resolvedID == "" {
		if def, err := s.repo.GetDefault(model.ThemeKindPush); err == nil {
			resolvedID = def.ID
		} else {
			resolvedID = "push_classic"
		}
	}
	cfgMap := s.GetThemeConfigAnyMap(resolvedID)
	rendered, err := s.renderer.Render(resolvedID, siteName, digestTitle, articles, cfgMap)
	return resolvedID, rendered, err
}

func (s *ThemeService) PreviewPushTheme(themeID string, overrides map[string]any) (*module.RenderedPush, error) {
	siteName := "Utopia Daily"
	if s.cfgRepo != nil {
		if v, err := s.cfgRepo.Get("server_name"); err == nil && v != "" {
			siteName = v
		}
	}
	cfgMap := s.GetThemeConfigAnyMap(themeID)
	for k, v := range overrides {
		cfgMap[k] = v
	}
	sample := []mailer.DigestArticle{
		{
			Title:       "Open-Source Local AI Inference Reaches New Efficiency Milestone",
			Summary:     "Researchers demonstrate quantized embedding and classification pipelines running smoothly on commodity hardware with minimal memory overhead.",
			SourceName:  "Tech Wire",
			Author:      "Editorial Desk",
			ExternalURL: "https://example.com/article-1",
			PublishedAt: time.Now().Format("2006-01-02 15:04"),
		},
		{
			Title:       "Modular Plugin Runtimes Simplify Cross-Platform Automation",
			Summary:     "Supporting Python, Node.js, and TypeScript plugins under a unified sandboxed interface allows rapid ecosystem growth.",
			SourceName:  "Developer Weekly",
			Author:      "System Team",
			ExternalURL: "https://example.com/article-2",
			PublishedAt: time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04"),
		},
	}
	return s.renderer.Render(themeID, siteName, "Daily Digest Preview", sample, cfgMap)
}

func (s *ThemeService) NewspaperPayload() (map[string]any, error) {
	return s.NewspaperPayloadWithOptions(false)
}

func (s *ThemeService) NewspaperPayloadWithOptions(includeDisabled bool) (map[string]any, error) {
	themes, err := s.ListThemes(model.ThemeKindNewspaper, !includeDisabled)
	if err != nil {
		return nil, err
	}
	active := "classic"
	if s.cfgRepo != nil {
		if v, err := s.cfgRepo.Get("newspaper_theme"); err == nil && strings.TrimSpace(v) != "" {
			active = strings.TrimSpace(v)
		}
	}
	configs := make(map[string]map[string]any, len(themes))
	for _, th := range themes {
		configs[th.ID] = s.GetThemeConfigAnyMap(th.ID)
	}
	return map[string]any{
		"themes":        themes,
		"default_theme": active,
		"theme_configs": configs,
	}, nil
}
