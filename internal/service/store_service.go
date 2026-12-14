package service

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/store"
)

type CatalogEntryView struct {
	store.StoreItem
	RepositoryID     uint   `json:"repository_id"`
	RepositoryName   string `json:"repository_name"`
	Installed        bool   `json:"installed"`
	InstalledVersion string `json:"installed_version,omitempty"`
	UpdateAvailable  bool   `json:"update_available"`
	Compatible       bool   `json:"compatible"`
}

type CatalogRepoError struct {
	RepositoryID uint   `json:"repository_id"`
	Name         string `json:"name"`
	Error        string `json:"error"`
}

type CatalogResponse struct {
	Items      []CatalogEntryView `json:"items"`
	RepoErrors []CatalogRepoError `json:"repo_errors,omitempty"`
}

type StoreService struct {
	repo       *repository.StoreRepository
	modRepo    *repository.ModuleRepository
	themeRepo  *repository.ThemeRepository
	scraperSvc *ScraperService
	themeSvc   *ThemeService
	installer  *store.Installer
	baseCfg    *config.Config
	bus        *event.Bus
}

func NewStoreService(
	repo *repository.StoreRepository,
	modRepo *repository.ModuleRepository,
	themeRepo *repository.ThemeRepository,
	scraperSvc *ScraperService,
	themeSvc *ThemeService,
	baseCfg *config.Config,
	bus *event.Bus,
) *StoreService {
	return &StoreService{
		repo:       repo,
		modRepo:    modRepo,
		themeRepo:  themeRepo,
		scraperSvc: scraperSvc,
		themeSvc:   themeSvc,
		installer:  store.NewInstaller(),
		baseCfg:    baseCfg,
		bus:        bus,
	}
}

func (s *StoreService) ListRepositories() ([]model.StoreRepository, error) {
	list, err := s.repo.ListRepositories(false)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return list, nil
}

type StoreRepoInput struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
}

func (s *StoreService) CreateRepository(in StoreRepoInput) (*model.StoreRepository, error) {
	name := strings.TrimSpace(in.Name)
	rawURL := strings.TrimSpace(in.URL)
	if name == "" || rawURL == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := store.ValidateHTTPURL(rawURL); err != nil {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
	}
	prio := in.Priority
	if prio <= 0 {
		prio = 100
	}
	rec := &model.StoreRepository{
		Name:     name,
		URL:      rawURL,
		Enabled:  in.Enabled,
		Priority: prio,
	}
	if err := s.repo.CreateRepository(rec); err != nil {
		return nil, common.SanitizeDBError(err)
	}
	return rec, nil
}

func (s *StoreService) UpdateRepository(id uint, in StoreRepoInput) (*model.StoreRepository, error) {
	rec, err := s.repo.GetRepository(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	name := strings.TrimSpace(in.Name)
	rawURL := strings.TrimSpace(in.URL)
	if name == "" || rawURL == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := store.ValidateHTTPURL(rawURL); err != nil {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
	}
	rec.Name = name
	rec.URL = rawURL
	rec.Enabled = in.Enabled
	if in.Priority > 0 {
		rec.Priority = in.Priority
	}
	if err := s.repo.UpdateRepository(rec); err != nil {
		return nil, common.SanitizeDBError(err)
	}
	return rec, nil
}

func (s *StoreService) DeleteRepository(id uint) error {
	if err := s.repo.DeleteRepository(id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *StoreService) RefreshRepository(ctx context.Context, id uint) (*store.StoreIndex, error) {
	rec, err := s.repo.GetRepository(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	idx, err := s.installer.FetchIndex(ctx, rec.URL)
	if err != nil {
		_ = s.repo.RecordSyncResult(id, err.Error())
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	_ = s.repo.RecordSyncResult(id, "")
	return idx, nil
}

func (s *StoreService) ListInstallations(kind string) ([]model.StoreInstallation, error) {
	list, err := s.repo.ListInstallations(kind)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return list, nil
}

func (s *StoreService) ListCatalog(ctx context.Context, kinds []string) (*CatalogResponse, error) {
	repos, err := s.repo.ListRepositories(true)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	installs, _ := s.repo.ListInstallations("")
	installedByKey := make(map[string]model.StoreInstallation, len(installs))
	for _, inst := range installs {
		installedByKey[inst.Kind+":"+inst.PackageID] = inst
	}

	kindFilter := make(map[string]bool)
	for _, k := range kinds {
		if trimmed := strings.TrimSpace(k); trimmed != "" {
			kindFilter[trimmed] = true
		}
	}

	seen := make(map[string]bool)
	resp := &CatalogResponse{
		Items: []CatalogEntryView{},
	}

	for _, r := range repos {
		idx, fetchErr := s.installer.FetchIndex(ctx, r.URL)
		if fetchErr != nil {
			_ = s.repo.RecordSyncResult(r.ID, fetchErr.Error())
			resp.RepoErrors = append(resp.RepoErrors, CatalogRepoError{
				RepositoryID: r.ID,
				Name:         r.Name,
				Error:        fetchErr.Error(),
			})
			continue
		}
		_ = s.repo.RecordSyncResult(r.ID, "")
		for _, item := range idx.Items {
			if !store.IsValidKind(item.Kind) {
				continue
			}
			if len(kindFilter) > 0 && !kindFilter[item.Kind] {
				continue
			}
			key := item.Kind + ":" + item.ID
			if seen[key] {
				continue
			}
			seen[key] = true

			compatible := true
			if strings.TrimSpace(item.MinCoreVersion) != "" && store.CompareVersion(config.Version, item.MinCoreVersion) < 0 {
				compatible = false
			}

			entry := CatalogEntryView{
				StoreItem:      item,
				RepositoryID:   r.ID,
				RepositoryName: r.Name,
				Compatible:     compatible,
			}
			if inst, ok := installedByKey[key]; ok {
				entry.Installed = true
				entry.InstalledVersion = inst.InstalledVersion
				entry.UpdateAvailable = store.CompareVersion(item.Version, inst.InstalledVersion) > 0
			}
			resp.Items = append(resp.Items, entry)
		}
	}
	return resp, nil
}

type StoreInstallInput struct {
	RepositoryID uint   `json:"repository_id"`
	PackageID    string `json:"package_id"`
	Kind         string `json:"kind"`
}

func (s *StoreService) InstallPackage(ctx context.Context, in StoreInstallInput) (*model.StoreInstallation, error) {
	if !store.IsValidKind(in.Kind) || strings.TrimSpace(in.PackageID) == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	repoRec, err := s.repo.GetRepository(in.RepositoryID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}

	idx, err := s.installer.FetchIndex(ctx, repoRec.URL)
	if err != nil {
		_ = s.repo.RecordSyncResult(repoRec.ID, err.Error())
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	_ = s.repo.RecordSyncResult(repoRec.ID, "")

	var targetItem *store.StoreItem
	for i := range idx.Items {
		if idx.Items[i].ID == in.PackageID && idx.Items[i].Kind == in.Kind {
			targetItem = &idx.Items[i]
			break
		}
	}
	if targetItem == nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if strings.TrimSpace(targetItem.MinCoreVersion) != "" && store.CompareVersion(config.Version, targetItem.MinCoreVersion) < 0 {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{
			"detail": "package requires newer core version " + targetItem.MinCoreVersion,
		})
	}

	if err := s.ensureNotBuiltin(in.PackageID, in.Kind); err != nil {
		return nil, err
	}

	_, targetDir, err := s.resolvePackageDirs(in.PackageID, in.Kind)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
	}

	actualSHA, err := s.installer.DownloadAndInstall(
		ctx,
		targetItem.DownloadURL,
		targetItem.SHA256,
		targetItem.ID,
		targetItem.Kind,
		targetDir,
	)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}

	repoID := repoRec.ID
	inst := &model.StoreInstallation{
		PackageID:        targetItem.ID,
		Kind:             targetItem.Kind,
		RepositoryID:     &repoID,
		InstalledVersion: targetItem.Version,
		SHA256:           actualSHA,
		InstallPath:      targetDir,
		InstalledAt:      time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}
	if err := s.repo.SaveInstallation(inst); err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}

	s.reloadTargetSubsystem(in.Kind)

	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.store.installed", map[string]any{
			"package": targetItem.ID,
			"kind":    targetItem.Kind,
			"version": targetItem.Version,
		}, nil, "store", targetItem.ID)
	}
	return inst, nil
}

func (s *StoreService) UninstallPackage(packageID, kind string) error {
	if !store.IsValidKind(kind) || strings.TrimSpace(packageID) == "" {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := s.ensureNotBuiltin(packageID, kind); err != nil {
		return err
	}
	baseDir, _, err := s.resolvePackageDirs(packageID, kind)
	if err != nil {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := store.SafeUninstall(baseDir, packageID); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	_ = s.repo.DeleteInstallation(packageID, kind)

	s.reloadTargetSubsystem(kind)

	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.store.uninstalled", map[string]any{
			"package": packageID,
			"kind":    kind,
		}, nil, "store", packageID)
	}
	return nil
}

func (s *StoreService) ensureNotBuiltin(packageID, kind string) error {
	if kind == store.KindScraper || kind == store.KindPush {
		if m, err := s.modRepo.GetByID(packageID); err == nil && m.Source == model.ModuleSourceBuiltin {
			return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": "cannot overwrite or uninstall built-in module"})
		}
	} else {
		if th, err := s.themeRepo.GetByID(packageID); err == nil && th.Source == model.ThemeSourceBuiltin {
			return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": "cannot overwrite or uninstall built-in theme"})
		}
	}
	return nil
}

func (s *StoreService) resolvePackageDirs(packageID, kind string) (string, string, error) {
	pluginsDir := "plugins"
	themesDir := "themes"
	if s.baseCfg != nil {
		if s.baseCfg.Storage.PluginsDir != "" {
			pluginsDir = s.baseCfg.Storage.PluginsDir
		}
		if s.baseCfg.Storage.ThemesDir != "" {
			themesDir = s.baseCfg.Storage.ThemesDir
		}
	}
	var baseDir string
	switch kind {
	case store.KindScraper:
		baseDir = filepath.Join(pluginsDir, "scrapers")
	case store.KindPush:
		baseDir = filepath.Join(pluginsDir, "push")
	case store.KindNewspaperTheme:
		baseDir = filepath.Join(themesDir, "newspaper")
	case store.KindPushTheme:
		baseDir = filepath.Join(themesDir, "push")
	default:
		return "", "", http.ErrNotSupported
	}
	return baseDir, filepath.Join(baseDir, packageID), nil
}

func (s *StoreService) reloadTargetSubsystem(kind string) {
	if kind == store.KindScraper || kind == store.KindPush {
		if s.scraperSvc != nil {
			_ = s.scraperSvc.ReloadAll()
		}
		return
	}
	if s.themeSvc != nil {
		_ = s.themeSvc.SyncAllThemes()
	}
}
