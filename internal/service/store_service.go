package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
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
	CoreVersion string             `json:"core_version"`
	Items       []CatalogEntryView `json:"items"`
	RepoErrors  []CatalogRepoError `json:"repo_errors,omitempty"`
}

type StoreUpdateResponse struct {
	UpdateCount  int                `json:"update_count"`
	CountsByKind map[string]int     `json:"counts_by_kind"`
	Updates      []CatalogEntryView `json:"updates"`
	RepoErrors   []CatalogRepoError `json:"repo_errors,omitempty"`
	CheckedAt    *time.Time         `json:"checked_at,omitempty"`
}

const (
	storeCatalogCacheTTL         = 5 * time.Minute
	storeBackgroundCheckInterval = 5 * time.Minute
)

type StoreInstallResult struct {
	*model.StoreInstallation
	EnvReady   bool   `json:"env_ready"`
	EnvWarning string `json:"env_warning,omitempty"`
}

type StoreService struct {
	repo         *repository.StoreRepository
	modRepo      *repository.ModuleRepository
	themeRepo    *repository.ThemeRepository
	scraperSvc   *ScraperService
	pushSvc      *PushService
	themeSvc     *ThemeService
	proxySvc     *ProxyService
	installer    *store.Installer
	baseCfg      *config.Config
	bus          *event.Bus
	cacheMu      sync.RWMutex
	cachedRemote []CatalogEntryView
	cachedErrors []CatalogRepoError
	cacheExpires time.Time
	checkedAt    *time.Time
	lastNotified string
	bgCancel     context.CancelFunc
	bgWg         sync.WaitGroup
}

func (s *StoreService) AttachProxyService(proxySvc *ProxyService) {
	s.proxySvc = proxySvc
}

func (s *StoreService) resolveOutboundContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if s.proxySvc != nil {
		return s.proxySvc.ResolveContextForGlobal(ctx)
	}
	return ctx
}

func (s *StoreService) InvalidateCatalogCache() {
	s.cacheMu.Lock()
	s.cachedRemote = nil
	s.cachedErrors = nil
	s.cacheExpires = time.Time{}
	s.cacheMu.Unlock()
}

// Start runs a background store index sync on startup and periodically checks for extension updates.
func (s *StoreService) Start(parentCtx context.Context) {
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	s.cacheMu.Lock()
	if s.bgCancel != nil {
		s.cacheMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parentCtx)
	s.bgCancel = cancel
	s.cacheMu.Unlock()

	s.bgWg.Add(1)
	go func() {
		defer s.bgWg.Done()
		startupTimer := time.NewTimer(3 * time.Second)
		defer startupTimer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-startupTimer.C:
			_, _ = s.CheckUpdates(ctx, nil, true)
		}

		ticker := time.NewTicker(storeBackgroundCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = s.CheckUpdates(ctx, nil, true)
			}
		}
	}()
}

// Stop stops the background store update checker gracefully.
func (s *StoreService) Stop() {
	s.cacheMu.Lock()
	cancel := s.bgCancel
	s.bgCancel = nil
	s.cacheMu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.bgWg.Wait()
}

func (s *StoreService) AttachPushService(pushSvc *PushService) {
	s.pushSvc = pushSvc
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
		maxPrio := 0
		if existing, listErr := s.repo.ListRepositories(false); listErr == nil {
			for _, ex := range existing {
				if ex.Priority > maxPrio {
					maxPrio = ex.Priority
				}
			}
		}
		prio = maxPrio + 10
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
	s.InvalidateCatalogCache()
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
	s.InvalidateCatalogCache()
	return rec, nil
}

func (s *StoreService) DeleteRepository(id uint) error {
	if err := s.repo.DeleteRepository(id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	s.InvalidateCatalogCache()
	return nil
}

func (s *StoreService) RefreshRepository(ctx context.Context, id uint) (*store.StoreIndex, error) {
	rec, err := s.repo.GetRepository(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	ctx = s.resolveOutboundContext(ctx)
	idx, err := s.installer.FetchIndexWithOptions(ctx, rec.URL, true)
	if err != nil {
		_ = s.repo.RecordSyncResult(id, err.Error())
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	_ = s.repo.RecordSyncResult(id, "")
	s.InvalidateCatalogCache()
	return idx, nil
}

func (s *StoreService) ListInstallations(kind string) ([]model.StoreInstallation, error) {
	list, err := s.repo.ListInstallations(kind)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return list, nil
}

func (s *StoreService) isPackageActuallyPresent(packageID, kind string) bool {
	if (kind == store.KindScraper || kind == store.KindPush) && s.scraperSvc != nil && s.scraperSvc.reg != nil {
		_, ok := s.scraperSvc.reg.GetModule(packageID)
		return ok
	}
	if (kind == store.KindNewspaperTheme || kind == store.KindPushTheme) && s.themeSvc != nil && s.themeSvc.reg != nil {
		_, ok := s.themeSvc.reg.Get(packageID)
		return ok
	}
	return true
}

func (s *StoreService) buildInstalledVersionMap() map[string]string {
	out := make(map[string]string)
	if s.repo != nil {
		if installs, err := s.repo.ListInstallations(""); err == nil {
			for _, inst := range installs {
				if !s.isPackageActuallyPresent(inst.PackageID, inst.Kind) {
					continue
				}
				out[inst.Kind+":"+inst.PackageID] = strings.TrimSpace(inst.InstalledVersion)
			}
		}
	}
	if s.modRepo != nil {
		for _, pair := range []struct {
			modKind   string
			storeKind string
		}{
			{model.ModuleKindScraper, store.KindScraper},
			{model.ModuleKindPush, store.KindPush},
		} {
			if mods, err := s.modRepo.ListByKind(pair.modKind); err == nil {
				for _, m := range mods {
					if m.Source != model.ModuleSourceExternal {
						continue
					}
					if !s.isPackageActuallyPresent(m.ID, pair.storeKind) {
						continue
					}
					key := pair.storeKind + ":" + m.ID
					if _, exists := out[key]; !exists && strings.TrimSpace(m.Version) != "" {
						out[key] = strings.TrimSpace(m.Version)
					}
				}
			}
		}
	}
	if s.themeRepo != nil {
		for _, pair := range []struct {
			themeKind string
			storeKind string
		}{
			{model.ThemeKindNewspaper, store.KindNewspaperTheme},
			{model.ThemeKindPush, store.KindPushTheme},
		} {
			if themes, err := s.themeRepo.ListByKind(pair.themeKind, false); err == nil {
				for _, th := range themes {
					if th.Source != model.ThemeSourceExternal {
						continue
					}
					if !s.isPackageActuallyPresent(th.ID, pair.storeKind) {
						continue
					}
					key := pair.storeKind + ":" + th.ID
					if _, exists := out[key]; !exists && strings.TrimSpace(th.Version) != "" {
						out[key] = strings.TrimSpace(th.Version)
					}
				}
			}
		}
	}
	return out
}

func (s *StoreService) loadRemoteCatalog(ctx context.Context, forceRefresh bool) ([]CatalogEntryView, []CatalogRepoError, error) {
	if !forceRefresh {
		s.cacheMu.RLock()
		if len(s.cachedRemote) > 0 && time.Now().Before(s.cacheExpires) {
			itemsCopy := make([]CatalogEntryView, len(s.cachedRemote))
			copy(itemsCopy, s.cachedRemote)
			errsCopy := make([]CatalogRepoError, len(s.cachedErrors))
			copy(errsCopy, s.cachedErrors)
			s.cacheMu.RUnlock()
			return itemsCopy, errsCopy, nil
		}
		s.cacheMu.RUnlock()
	}

	repos, err := s.repo.ListRepositories(true)
	if err != nil {
		return nil, nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}

	seen := make(map[string]bool)
	items := make([]CatalogEntryView, 0)
	var repoErrs []CatalogRepoError
	fetchCtx := s.resolveOutboundContext(ctx)

	for _, r := range repos {
		idx, fetchErr := s.installer.FetchIndexWithOptions(fetchCtx, r.URL, true)
		if fetchErr != nil {
			_ = s.repo.RecordSyncResult(r.ID, fetchErr.Error())
			repoErrs = append(repoErrs, CatalogRepoError{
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
			key := item.Kind + ":" + item.ID
			if seen[key] {
				continue
			}
			seen[key] = true

			compatible := true
			if strings.TrimSpace(item.MinCoreVersion) != "" && store.CompareVersion(config.Version, item.MinCoreVersion) < 0 {
				compatible = false
			}

			items = append(items, CatalogEntryView{
				StoreItem:      item,
				RepositoryID:   r.ID,
				RepositoryName: r.Name,
				Compatible:     compatible,
			})
		}
	}

	if len(items) > 0 {
		now := time.Now().UTC()
		s.cacheMu.Lock()
		s.cachedRemote = make([]CatalogEntryView, len(items))
		copy(s.cachedRemote, items)
		s.cachedErrors = make([]CatalogRepoError, len(repoErrs))
		copy(s.cachedErrors, repoErrs)
		s.cacheExpires = time.Now().Add(storeCatalogCacheTTL)
		s.checkedAt = &now
		s.cacheMu.Unlock()
	}
	return items, repoErrs, nil
}

func (s *StoreService) ListCatalog(ctx context.Context, kinds []string) (*CatalogResponse, error) {
	return s.ListCatalogWithOptions(ctx, kinds, false)
}

func (s *StoreService) ListCatalogWithOptions(ctx context.Context, kinds []string, forceRefresh bool) (*CatalogResponse, error) {
	remoteItems, repoErrs, err := s.loadRemoteCatalog(ctx, forceRefresh)
	if err != nil {
		return nil, err
	}
	installedByKey := s.buildInstalledVersionMap()

	kindFilter := make(map[string]bool)
	for _, k := range kinds {
		if trimmed := strings.TrimSpace(k); trimmed != "" {
			kindFilter[trimmed] = true
		}
	}

	resp := &CatalogResponse{
		CoreVersion: config.Version,
		Items:       make([]CatalogEntryView, 0, len(remoteItems)),
		RepoErrors:  repoErrs,
	}
	for _, item := range remoteItems {
		if len(kindFilter) > 0 && !kindFilter[item.Kind] {
			continue
		}
		entry := item
		key := entry.Kind + ":" + entry.ID
		if instVer, ok := installedByKey[key]; ok {
			entry.Installed = true
			entry.InstalledVersion = instVer
			entry.UpdateAvailable = store.CompareVersion(entry.Version, instVer) > 0
		}
		resp.Items = append(resp.Items, entry)
	}
	return resp, nil
}

func (s *StoreService) CheckUpdates(ctx context.Context, kinds []string, forceRefresh bool) (*StoreUpdateResponse, error) {
	cat, err := s.ListCatalogWithOptions(ctx, kinds, forceRefresh)
	if err != nil {
		return nil, err
	}
	countsByKind := make(map[string]int)
	updates := make([]CatalogEntryView, 0)
	sigParts := make([]string, 0)
	for _, item := range cat.Items {
		if item.UpdateAvailable {
			countsByKind[item.Kind]++
			updates = append(updates, item)
			if len(kinds) == 0 {
				sigParts = append(sigParts, item.Kind+":"+item.ID+"@"+item.Version)
			}
		}
	}

	s.cacheMu.RLock()
	var checkedCopy *time.Time
	if s.checkedAt != nil {
		ts := *s.checkedAt
		checkedCopy = &ts
	}
	s.cacheMu.RUnlock()

	if len(kinds) == 0 && len(updates) > 0 {
		sort.Strings(sigParts)
		sig := strings.Join(sigParts, ",")
		s.cacheMu.Lock()
		changed := sig != s.lastNotified
		if changed {
			s.lastNotified = sig
		}
		s.cacheMu.Unlock()
		if changed {
			slog.Info("Store updates available", "count", len(updates), "updates", sig)
			if s.bus != nil {
				s.bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.store.updates_available", map[string]any{
					"count": len(updates),
				}, map[string]any{"updates": sigParts}, "store", "catalog")
			}
		}
	} else if len(kinds) == 0 && len(updates) == 0 {
		s.cacheMu.Lock()
		s.lastNotified = ""
		s.cacheMu.Unlock()
	}

	return &StoreUpdateResponse{
		UpdateCount:  len(updates),
		CountsByKind: countsByKind,
		Updates:      updates,
		RepoErrors:   cat.RepoErrors,
		CheckedAt:    checkedCopy,
	}, nil
}

type StoreInstallInput struct {
	RepositoryID uint   `json:"repository_id"`
	PackageID    string `json:"package_id"`
	Kind         string `json:"kind"`
}

func (s *StoreService) InstallPackage(ctx context.Context, in StoreInstallInput) (*StoreInstallResult, error) {
	if !store.IsValidKind(in.Kind) || strings.TrimSpace(in.PackageID) == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	repoRec, err := s.repo.GetRepository(in.RepositoryID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}

	outCtx := s.resolveOutboundContext(ctx)
	idx, err := s.installer.FetchIndexWithOptions(outCtx, repoRec.URL, true)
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

	baseDir, targetDir, err := s.resolvePackageDirs(in.PackageID, in.Kind)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
	}

	var backupDir string
	hadExisting := false
	if st, statErr := os.Stat(targetDir); statErr == nil && st.IsDir() {
		hadExisting = true
		tmpBak, mkErr := os.MkdirTemp("", "utd-store-bak-*")
		if mkErr == nil {
			bakTarget := filepath.Join(tmpBak, targetItem.ID)
			if cpErr := copyDirRecursive(targetDir, bakTarget); cpErr == nil {
				backupDir = tmpBak
			} else {
				_ = os.RemoveAll(tmpBak)
			}
		}
	}
	if backupDir != "" {
		defer func() { _ = os.RemoveAll(backupDir) }()
	}

	actualSHA, err := s.installer.DownloadAndInstall(
		outCtx,
		targetItem.DownloadURL,
		targetItem.SHA256,
		targetItem.ID,
		targetItem.Kind,
		targetDir,
	)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}

	rollback := func() {
		_ = store.SafeUninstall(baseDir, targetItem.ID)
		if hadExisting && backupDir != "" {
			_ = copyDirRecursive(filepath.Join(backupDir, targetItem.ID), targetDir)
		}
		if in.Kind == store.KindScraper || in.Kind == store.KindPush {
			if !hadExisting && s.modRepo != nil {
				_ = s.modRepo.DeleteModuleCascade(targetItem.ID)
			}
		}
		s.reloadTargetSubsystem(in.Kind)
	}

	s.reloadTargetSubsystem(in.Kind)

	envReady := true
	envWarning := ""
	if in.Kind == store.KindScraper && s.scraperSvc != nil {
		if _, prepErr := s.scraperSvc.PrepareEnv(outCtx, targetItem.ID); prepErr != nil {
			envReady = false
			envWarning = extractErrDetail(prepErr)
			if s.modRepo != nil {
				_ = s.modRepo.SetEnvReady(targetItem.ID, false)
			}
		}
	} else if in.Kind == store.KindPush && s.pushSvc != nil {
		if _, prepErr := s.pushSvc.PrepareEnv(outCtx, targetItem.ID); prepErr != nil {
			envReady = false
			envWarning = extractErrDetail(prepErr)
			if s.modRepo != nil {
				_ = s.modRepo.SetEnvReady(targetItem.ID, false)
			}
		}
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
		rollback()
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	s.InvalidateCatalogCache()

	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategoryModule, "event.store.installed", map[string]any{
			"package": targetItem.ID,
			"kind":    targetItem.Kind,
			"version": targetItem.Version,
		}, nil, "store", targetItem.ID)
	}
	return &StoreInstallResult{
		StoreInstallation: inst,
		EnvReady:          envReady,
		EnvWarning:        envWarning,
	}, nil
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
	if (kind == store.KindScraper || kind == store.KindPush) && s.modRepo != nil {
		_ = s.modRepo.DeleteModuleCascade(packageID)
	}
	s.InvalidateCatalogCache()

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
	pluginsDir := filepath.Join("data", "plugins")
	themesDir := filepath.Join("data", "themes")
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

func extractErrDetail(err error) string {
	if err == nil {
		return ""
	}
	var apiErr *common.APIError
	if errors.As(err, &apiErr) && apiErr != nil {
		if d, ok := apiErr.Params["detail"].(string); ok && strings.TrimSpace(d) != "" {
			return strings.TrimSpace(d)
		}
	}
	return err.Error()
}

func copyDirRecursive(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}
		defer func() { _ = out.Close() }()
		_, err = io.Copy(out, in)
		return err
	})
}
