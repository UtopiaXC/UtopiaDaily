package service

import (
	"net/http"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

type DataArticleTagDTO struct {
	TagID      uint     `json:"tag_id"`
	Tag        string   `json:"tag"`
	GroupName  string   `json:"group_name"`
	Confidence float64  `json:"confidence"`
	Provider   string   `json:"provider"`
	Reason     string   `json:"reason,omitempty"`
	Keywords   []string `json:"keywords,omitempty"`
}

type DataArticleSummaryDTO struct {
	ID                 uint                `json:"id"`
	ModuleID           string              `json:"module_id"`
	TaskKey            string              `json:"task_key,omitempty"`
	Title              string              `json:"title"`
	Summary            string              `json:"summary"`
	AITitle            string              `json:"ai_title,omitempty"`
	AISummary          string              `json:"ai_summary,omitempty"`
	TranslatedTitle    string              `json:"translated_title,omitempty"`
	TranslatedSummary  string              `json:"translated_summary,omitempty"`
	TranslatedLanguage string              `json:"translated_language,omitempty"`
	Source             string              `json:"source"`
	Author             string              `json:"author,omitempty"`
	FromURL            string              `json:"from_url"`
	ContentType        string              `json:"content_type"`
	RenderType         string              `json:"render_type"`
	DatetimeReleased   time.Time           `json:"datetime_released"`
	CreatedAt          time.Time           `json:"created_at"`
	Tags               []DataArticleTagDTO `json:"tags"`
}

type DataArticleDetailDTO struct {
	DataArticleSummaryDTO
	Fingerprint string                   `json:"fingerprint"`
	Content     string                   `json:"content"`
	Quotation   *NewspaperQuotationDTO   `json:"quotation,omitempty"`
	Attachments []NewspaperAttachmentDTO `json:"attachments,omitempty"`
}

type DataService struct {
	scraperRepo *repository.ScraperRepository
	clsRepo     *repository.ClassificationRepository
	roleRepo    *repository.RoleRepository
	modRepo     *repository.ModuleRepository
	clsSvc      *ClassificationService
}

func NewDataService(
	scraperRepo *repository.ScraperRepository,
	clsRepo *repository.ClassificationRepository,
	clsSvc *ClassificationService,
) *DataService {
	return &DataService{
		scraperRepo: scraperRepo,
		clsRepo:     clsRepo,
		clsSvc:      clsSvc,
	}
}

func (s *DataService) AttachRoleRepository(roleRepo *repository.RoleRepository) {
	s.roleRepo = roleRepo
}

func (s *DataService) AttachModuleRepository(modRepo *repository.ModuleRepository) {
	s.modRepo = modRepo
}

func (s *DataService) BuildModuleOptions(moduleIDs []string) []ModuleOptionDTO {
	nameMap := make(map[string]string)
	if s.modRepo != nil {
		if mods, err := s.modRepo.ListByKind(model.ModuleKindScraper); err == nil {
			for _, m := range mods {
				nameMap[m.ID] = m.NameKey
			}
		}
	}
	out := make([]ModuleOptionDTO, 0, len(moduleIDs))
	for _, id := range moduleIDs {
		nk := nameMap[id]
		if nk == "" {
			nk = id
		}
		out = append(out, ModuleOptionDTO{
			ID:      id,
			NameKey: nk,
			Kind:    model.ModuleKindScraper,
		})
	}
	return out
}

func (s *DataService) ListArticles(params repository.DataQueryParams) ([]DataArticleSummaryDTO, int64, []string, error) {
	return s.ListArticlesForRole(params, 0, "admin")
}

func (s *DataService) ListArticlesForRole(params repository.DataQueryParams, roleID uint, roleName string) ([]DataArticleSummaryDTO, int64, []string, error) {
	isAdmin := true
	var allowedIDs []string
	var allowedSet map[string]bool
	if s.roleRepo != nil {
		isAdmin, allowedIDs, allowedSet = ResolveAllowedModuleSet(s.roleRepo, roleID, roleName)
	}
	if !isAdmin {
		params.EnforceWhitelist = true
		params.AllowedModuleIDs = allowedIDs
	}
	rows, total, err := s.scraperRepo.QueryPaginated(params)
	if err != nil {
		return nil, 0, nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	rawMods, _ := s.scraperRepo.ListDistinctModuleIDs()
	mods := make([]string, 0, len(rawMods))
	for _, m := range rawMods {
		if isAdmin || allowedSet[m] {
			mods = append(mods, m)
		}
	}
	out := make([]DataArticleSummaryDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDataSummaryDTO(r))
	}
	return out, total, mods, nil
}

func (s *DataService) GetArticleDetail(id uint) (*DataArticleDetailDTO, error) {
	return s.GetArticleDetailForRole(id, 0, "admin")
}

func (s *DataService) GetArticleDetailForRole(id, roleID uint, roleName string) (*DataArticleDetailDTO, error) {
	rec, err := s.scraperRepo.GetDetailByID(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if s.roleRepo != nil {
		isAdmin, _, allowedSet := ResolveAllowedModuleSet(s.roleRepo, roleID, roleName)
		if !isAdmin && !allowedSet[rec.ModuleID] {
			return nil, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
		}
	}
	dto := &DataArticleDetailDTO{
		DataArticleSummaryDTO: toDataSummaryDTO(*rec),
		Fingerprint:           rec.Fingerprint,
		Content:               rec.Content,
	}
	if rec.QuotationContent != "" {
		dto.Quotation = &NewspaperQuotationDTO{
			Content: rec.QuotationContent,
			From:    rec.QuotationFrom,
			URL:     rec.QuotationURL,
		}
	}
	for _, att := range rec.Attachments {
		dto.Attachments = append(dto.Attachments, NewspaperAttachmentDTO{
			URL:  att.OriginalURL,
			Type: att.MediaType,
		})
	}
	return dto, nil
}

func (s *DataService) DeleteArticles(ids []uint) (int64, error) {
	return s.DeleteArticlesForRole(ids, 0, "admin")
}

func (s *DataService) DeleteArticlesForRole(ids []uint, roleID uint, roleName string) (int64, error) {
	if len(ids) == 0 {
		return 0, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if s.roleRepo != nil {
		isAdmin, _, allowedSet := ResolveAllowedModuleSet(s.roleRepo, roleID, roleName)
		if !isAdmin {
			pairs, err := s.scraperRepo.GetBatchModuleMap(ids)
			if err != nil {
				return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
			}
			for _, p := range pairs {
				if !allowedSet[p.ModuleID] {
					return 0, common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
				}
			}
		}
	}
	cnt, err := s.scraperRepo.DeleteByIDs(ids)
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return cnt, nil
}

func (s *DataService) AddTag(resultID, tagID uint) error {
	if resultID == 0 || tagID == 0 {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if _, err := s.scraperRepo.GetDetailByID(resultID); err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if err := s.clsRepo.AddManualResultTag(resultID, tagID); err != nil {
		return common.SanitizeDBError(err)
	}
	return nil
}

func (s *DataService) RemoveTag(resultID, tagID uint) error {
	if resultID == 0 || tagID == 0 {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := s.clsRepo.RemoveResultTag(resultID, tagID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *DataService) EnqueueReclassify(ids []uint) (int, error) {
	if len(ids) == 0 {
		return 0, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	pairs, err := s.scraperRepo.GetBatchModuleMap(ids)
	if err != nil {
		return 0, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return s.clsSvc.EnqueueBatch(pairs)
}

func toDataSummaryDTO(r model.ScraperResult) DataArticleSummaryDTO {
	tags := make([]DataArticleTagDTO, 0, len(r.ResultTags))
	for _, rt := range r.ResultTags {
		if rt.Tag != nil {
			gName := ""
			if rt.Tag.Group != nil {
				gName = rt.Tag.Group.Name
			}
			tags = append(tags, DataArticleTagDTO{
				TagID:      rt.TagID,
				Tag:        rt.Tag.Name,
				GroupName:  gName,
				Confidence: rt.Confidence,
				Provider:   rt.Provider,
				Reason:     rt.Reason,
				Keywords:   repository.ExtractResultTagKeywords(rt),
			})
		}
	}
	return DataArticleSummaryDTO{
		ID:                 r.ID,
		ModuleID:           r.ModuleID,
		TaskKey:            r.TaskKey,
		Title:              r.Title,
		Summary:            r.Summary,
		AITitle:            r.AITitle,
		AISummary:          r.AISummary,
		TranslatedTitle:    r.TranslatedTitle,
		TranslatedSummary:  r.TranslatedSummary,
		TranslatedLanguage: r.TranslatedLanguage,
		Source:             r.Source,
		Author:             r.Author,
		FromURL:            r.FromURL,
		ContentType:        r.ContentType,
		RenderType:         r.RenderType,
		DatetimeReleased:   r.DatetimeReleased,
		CreatedAt:          r.CreatedAt,
		Tags:               tags,
	}
}
