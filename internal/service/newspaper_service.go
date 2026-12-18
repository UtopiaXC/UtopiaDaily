package service

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

type NewspaperQuotationDTO struct {
	Content string `json:"content"`
	From    string `json:"from"`
	URL     string `json:"url,omitempty"`
}

type NewspaperAttachmentDTO struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

type NewspaperTagDTO struct {
	Tag        string   `json:"tag"`
	GroupName  string   `json:"group_name,omitempty"`
	Confidence float64  `json:"confidence"`
	Provider   string   `json:"provider,omitempty"`
	Keywords   []string `json:"keywords,omitempty"`
}

type NewspaperArticleDTO struct {
	ID                       uint                     `json:"id"`
	ModuleID                 string                   `json:"module_id"`
	ModuleName               string                   `json:"module_name,omitempty"`
	Title                    string                   `json:"title"`
	Summary                  string                   `json:"summary"`
	AITitle                  string                   `json:"ai_title,omitempty"`
	AISummary                string                   `json:"ai_summary,omitempty"`
	SourceLanguage           string                   `json:"source_language,omitempty"`
	TranslatedTitle          string                   `json:"translated_title,omitempty"`
	TranslatedSummary        string                   `json:"translated_summary,omitempty"`
	TranslatedLanguage       string                   `json:"translated_language,omitempty"`
	ShowSummaryBeforeContent bool                     `json:"show_summary_before_content,omitempty"`
	ShowTags                 *bool                    `json:"show_tags,omitempty"`
	ShowSummary              *bool                    `json:"show_summary,omitempty"`
	ShowAuthor               *bool                    `json:"show_author,omitempty"`
	CollapseLongContent      *bool                    `json:"collapse_long_content,omitempty"`
	MaxContentLength         *int                     `json:"max_content_length,omitempty"`
	MaxImageCount            *int                     `json:"max_image_count,omitempty"`
	Source                   string                   `json:"source"`
	Author                   string                   `json:"author,omitempty"`
	FromURL                  string                   `json:"from_url"`
	Content                  string                   `json:"content"`
	ContentType              string                   `json:"content_type"`
	RenderType               string                   `json:"render_type"`
	DatetimeReleased         time.Time                `json:"datetime_released"`
	Quotation                *NewspaperQuotationDTO   `json:"quotation,omitempty"`
	Attachments              []NewspaperAttachmentDTO `json:"attachments,omitempty"`
	Tags                     []NewspaperTagDTO        `json:"tags,omitempty"`
}

type NewspaperSourceDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type NewspaperResponse struct {
	Config        NewspaperConfig       `json:"config"`
	Sources       []string              `json:"sources"`
	SourceModules []NewspaperSourceDTO  `json:"source_modules,omitempty"`
	News          []NewspaperArticleDTO `json:"news"`
}

type NewspaperService struct {
	scraperRepo *repository.ScraperRepository
	newsRepo    *repository.NewspaperRepository
	modRepo     *repository.ModuleRepository
	clsRepo     *repository.ClassificationRepository
	roleRepo    *repository.RoleRepository
	cfgService  *ConfigService
}

func NewNewspaperService(
	scraperRepo *repository.ScraperRepository,
	newsRepo *repository.NewspaperRepository,
	modRepo *repository.ModuleRepository,
	cfgService *ConfigService,
) *NewspaperService {
	return &NewspaperService{
		scraperRepo: scraperRepo,
		newsRepo:    newsRepo,
		modRepo:     modRepo,
		cfgService:  cfgService,
	}
}

func (s *NewspaperService) AttachClassificationRepository(clsRepo *repository.ClassificationRepository) {
	s.clsRepo = clsRepo
}

func (s *NewspaperService) AttachRoleRepository(roleRepo *repository.RoleRepository) {
	s.roleRepo = roleRepo
}

func (s *NewspaperService) ListSourceClassificationMeta() []SourceClassificationMetaDTO {
	var cfgRepo *repository.ConfigRepository
	if s.cfgService != nil {
		cfgRepo = s.cfgService.cfgRepo
	}
	return ResolveSourceClassificationMeta(s.modRepo, s.clsRepo, cfgRepo)
}

func (s *NewspaperService) GetLatest(sourceFilter string) (*NewspaperResponse, error) {
	return s.GetLatestForRole(sourceFilter, 0, "")
}

func (s *NewspaperService) GetLatestForRole(sourceFilter string, roleID uint, roleName string) (*NewspaperResponse, error) {
	cfg := s.cfgService.GetNewspaperConfig()

	isAdmin := true
	var allowedSet map[string]bool
	if s.roleRepo != nil {
		isAdmin, _, allowedSet = ResolveAllowedModuleSet(s.roleRepo, roleID, roleName)
	}

	var rows []model.ScraperResult
	summaryOnlyMap := make(map[string]bool)
	modCfgMap := make(map[string]model.NewspaperModuleConfig)
	modNameMap := make(map[string]string)
	if s.newsRepo != nil && s.modRepo != nil {
		scrapers, _ := s.modRepo.ListByKind(model.ModuleKindScraper)
		for _, m := range scrapers {
			if m.NameKey != "" {
				modNameMap[m.ID] = m.NameKey
			}
		}
		cfgMap, _ := s.newsRepo.GetModuleConfigMap()
		modCfgMap = cfgMap
		tagMap, _ := s.newsRepo.GetModuleTagMap()

		seenIDs := make(map[uint]bool)
		hasExplicitScraper := len(scrapers) > 0

		if hasExplicitScraper {
			for _, m := range scrapers {
				if !isAdmin && !allowedSet[m.ID] {
					continue
				}
				mc, hasRow := cfgMap[m.ID]
				if hasRow && !mc.Visible {
					continue
				}
				if hasRow && mc.SummaryOnly {
					summaryOnlyMap[m.ID] = true
				}
				lookback := cfg.LookbackDays
				modLimit := cfg.MaxItems
				if hasRow && mc.OverrideGlobal {
					if mc.LookbackDaysOverride > 0 {
						lookback = mc.LookbackDaysOverride
					}
					if mc.MaxItemsOverride > 0 {
						modLimit = mc.MaxItemsOverride
					}
				}
				if lookback <= 0 {
					lookback = 1
				}
				since := time.Now().AddDate(0, 0, -lookback)
				modRows, err := s.scraperRepo.QueryForPushSource(since, modLimit, m.ID, tagMap[m.ID], mc.TagMatchMode)
				if err != nil {
					return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
				}
				for _, r := range modRows {
					if !seenIDs[r.ID] {
						seenIDs[r.ID] = true
						rows = append(rows, r)
					}
				}
			}
		} else {
			var err error
			rows, err = s.scraperRepo.QueryRecent(cfg.LookbackDays, cfg.MaxItems, nil)
			if err != nil {
				return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
			}
		}
	} else {
		var err error
		rows, err = s.scraperRepo.QueryRecent(cfg.LookbackDays, cfg.MaxItems, nil)
		if err != nil {
			return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
	}

	if cfg.Sort == "source" {
		sort.SliceStable(rows, func(i, j int) bool {
			si := strings.ToLower(rows[i].ModuleID)
			if si == "" {
				si = strings.ToLower(rows[i].Source)
			}
			sj := strings.ToLower(rows[j].ModuleID)
			if sj == "" {
				sj = strings.ToLower(rows[j].Source)
			}
			if si != sj {
				return si < sj
			}
			if !rows[i].DatetimeReleased.Equal(rows[j].DatetimeReleased) {
				return rows[i].DatetimeReleased.After(rows[j].DatetimeReleased)
			}
			return rows[i].ID > rows[j].ID
		})
	} else {
		sort.SliceStable(rows, func(i, j int) bool {
			if !rows[i].DatetimeReleased.Equal(rows[j].DatetimeReleased) {
				return rows[i].DatetimeReleased.After(rows[j].DatetimeReleased)
			}
			return rows[i].ID > rows[j].ID
		})
	}

	sourceSet := make(map[string]bool)
	sources := make([]string, 0)
	sourceModules := make([]NewspaperSourceDTO, 0)
	articles := make([]NewspaperArticleDTO, 0, len(rows))

	for _, r := range rows {
		if !isAdmin && !allowedSet[r.ModuleID] {
			continue
		}
		modKey := strings.TrimSpace(r.ModuleID)
		if modKey == "" {
			modKey = strings.TrimSpace(r.Source)
		}
		modName := strings.TrimSpace(modNameMap[r.ModuleID])
		if modName == "" {
			if strings.TrimSpace(r.Source) != "" {
				modName = strings.TrimSpace(r.Source)
			} else {
				modName = modKey
			}
		}
		if modKey != "" && !sourceSet[modKey] {
			sourceSet[modKey] = true
			sources = append(sources, modKey)
			sourceModules = append(sourceModules, NewspaperSourceDTO{
				ID:   modKey,
				Name: modName,
			})
		}
		if sourceFilter != "" && !strings.EqualFold(r.Source, sourceFilter) && !strings.EqualFold(r.ModuleID, sourceFilter) {
			continue
		}
		if len(articles) >= cfg.MaxItems {
			continue
		}

		showTags := cfg.ShowTags
		showSummary := cfg.ShowSummary
		showAuthor := cfg.ShowAuthor
		useAITitle := cfg.UseAITitle
		useTransTitle := cfg.UseTranslatedTitle
		useAISummary := cfg.UseAISummary
		useTransSummary := cfg.UseTranslatedSummary
		collapseLong := cfg.CollapseLongContent
		maxContentLen := cfg.MaxContentLength
		maxImageCount := cfg.MaxImageCount
		if mc, ok := modCfgMap[r.ModuleID]; ok && mc.OverrideGlobal {
			showTags = mc.ShowTags
			showSummary = mc.ShowSummary
			showAuthor = mc.ShowAuthor
			useAITitle = mc.UseAITitle
			useTransTitle = mc.UseTranslatedTitle
			useAISummary = mc.UseAISummary
			useTransSummary = mc.UseTranslatedSummary
			collapseLong = mc.CollapseLongContent
			maxContentLen = mc.MaxContentLength
			maxImageCount = mc.MaxImageCount
		}

		resolved := ResolveArticleDisplay(r, useAITitle, useTransTitle, useAISummary, useTransSummary)
		content := resolved.Content
		contentType := r.ContentType
		renderType := r.RenderType
		summaryOnly := summaryOnlyMap[r.ModuleID]
		if summaryOnly {
			content = ""
			contentType = "markdown"
			renderType = "raw"
		}
		dto := NewspaperArticleDTO{
			ID:                       r.ID,
			ModuleID:                 r.ModuleID,
			ModuleName:               modNameMap[r.ModuleID],
			Title:                    resolved.Title,
			Summary:                  resolved.Summary,
			AITitle:                  r.AITitle,
			AISummary:                r.AISummary,
			SourceLanguage:           r.SourceLanguage,
			TranslatedTitle:          r.TranslatedTitle,
			TranslatedSummary:        r.TranslatedSummary,
			TranslatedLanguage:       r.TranslatedLanguage,
			ShowSummaryBeforeContent: resolved.ShowSummaryBeforeContent,
			ShowTags:                 &showTags,
			ShowSummary:              &showSummary,
			ShowAuthor:               &showAuthor,
			CollapseLongContent:      &collapseLong,
			MaxContentLength:         &maxContentLen,
			MaxImageCount:            &maxImageCount,
			Source:                   r.Source,
			Author:                   r.Author,
			FromURL:                  r.FromURL,
			Content:                  content,
			ContentType:              contentType,
			RenderType:               renderType,
			DatetimeReleased:         r.DatetimeReleased,
		}
		if r.QuotationContent != "" {
			dto.Quotation = &NewspaperQuotationDTO{
				Content: r.QuotationContent,
				From:    r.QuotationFrom,
				URL:     r.QuotationURL,
			}
		}
		if !summaryOnly && len(r.Attachments) > 0 {
			atts := make([]NewspaperAttachmentDTO, 0, len(r.Attachments))
			for _, att := range r.Attachments {
				atts = append(atts, NewspaperAttachmentDTO{
					URL:  att.OriginalURL,
					Type: att.MediaType,
				})
			}
			dto.Attachments = atts
		}
		if len(r.ResultTags) > 0 {
			tags := make([]NewspaperTagDTO, 0, len(r.ResultTags))
			for _, rt := range r.ResultTags {
				if rt.Tag != nil {
					gName := ""
					if rt.Tag.Group != nil {
						gName = rt.Tag.Group.Name
					}
					tags = append(tags, NewspaperTagDTO{
						Tag:        rt.Tag.Name,
						GroupName:  gName,
						Confidence: rt.Confidence,
						Provider:   rt.Provider,
						Keywords:   repository.ExtractResultTagKeywords(rt),
					})
				}
			}
			dto.Tags = tags
		}
		articles = append(articles, dto)
	}

	sort.Strings(sources)
	sort.SliceStable(sourceModules, func(i, j int) bool {
		return strings.ToLower(sourceModules[i].ID) < strings.ToLower(sourceModules[j].ID)
	})

	return &NewspaperResponse{
		Config:        cfg,
		Sources:       sources,
		SourceModules: sourceModules,
		News:          articles,
	}, nil
}

func (s *NewspaperService) ListModuleConfigs() ([]repository.NewspaperModuleConfigDTO, error) {
	items, err := s.newsRepo.ListModuleConfigs()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return items, nil
}

func (s *NewspaperService) SaveModuleConfigs(items []repository.NewspaperModuleConfigInput) error {
	if err := s.newsRepo.SaveModuleConfigs(items); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}
