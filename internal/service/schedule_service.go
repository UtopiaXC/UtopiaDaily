package service

import (
	"context"
	"net/http"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/scheduler"
)

type ScheduleJobDTO struct {
	ID            uint       `json:"id"`
	ModuleID      string     `json:"module_id"`
	ModuleKind    string     `json:"module_kind"`
	ModuleName    string     `json:"module_name"`
	ModuleEnabled bool       `json:"module_enabled"`
	TaskKey       string     `json:"task_key"`
	NameKey       string     `json:"name_key"`
	DescKey       string     `json:"description_key"`
	CronExpr      string     `json:"cron_expr"`
	Enabled       bool       `json:"enabled"`
	LastRunAt     *time.Time `json:"last_run_at,omitempty"`
	LastStatus    string     `json:"last_status"`
	LastError     string     `json:"last_error,omitempty"`
}

type TaskDispatcher struct {
	scraperSvc *ScraperService
	pushSvc    *PushService
}

func NewTaskDispatcher(scraperSvc *ScraperService, pushSvc *PushService) *TaskDispatcher {
	return &TaskDispatcher{
		scraperSvc: scraperSvc,
		pushSvc:    pushSvc,
	}
}

func (d *TaskDispatcher) ExecuteModuleTask(ctx context.Context, kind, moduleID, taskKey string) error {
	if _, ok := ctx.Value(scheduleTriggerKey{}).(string); !ok {
		ctx = WithScheduleTrigger(ctx, "schedule")
	}
	switch kind {
	case module.KindScraper:
		_, err := d.scraperSvc.RunTask(ctx, moduleID, taskKey)
		return err
	default:
		return common.NewAPIError(http.StatusBadRequest, common.ErrScheduleTaskNotFound)
	}
}

func (d *TaskDispatcher) ExecuteUserSubscription(ctx context.Context, subscriptionID uint) error {
	return d.pushSvc.ExecuteUserSubscription(ctx, subscriptionID)
}

type ScheduleService struct {
	modRepo    *repository.ModuleRepository
	dispatcher *TaskDispatcher
	onReload   func()
}

func NewScheduleService(modRepo *repository.ModuleRepository, dispatcher *TaskDispatcher) *ScheduleService {
	return &ScheduleService{
		modRepo:    modRepo,
		dispatcher: dispatcher,
	}
}

func (s *ScheduleService) SetOnReload(fn func()) {
	s.onReload = fn
}

func (s *ScheduleService) ListJobs() ([]ScheduleJobDTO, error) {
	jobs, err := s.modRepo.ListScheduleJobs()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	out := make([]ScheduleJobDTO, 0, len(jobs))
	for _, j := range jobs {
		dto := ScheduleJobDTO{
			ID:         j.ID,
			ModuleID:   j.ModuleID,
			TaskKey:    j.TaskKey,
			NameKey:    j.NameKey,
			DescKey:    j.DescriptionKey,
			CronExpr:   j.CronExpr,
			Enabled:    j.Enabled,
			LastRunAt:  j.LastRunAt,
			LastStatus: j.LastStatus,
			LastError:  j.LastError,
		}
		if j.Module != nil {
			dto.ModuleKind = j.Module.Kind
			dto.ModuleName = j.Module.NameKey
			dto.ModuleEnabled = j.Module.Enabled
		}
		out = append(out, dto)
	}
	return out, nil
}

type ScheduleBatchUpdateItem struct {
	ID       uint   `json:"id"`
	CronExpr string `json:"cron_expr"`
	Enabled  bool   `json:"enabled"`
}

func (s *ScheduleService) UpdateJob(id uint, cronExpr string, enabled bool) error {
	job, err := s.modRepo.GetScheduleJob(id)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrScheduleTaskNotFound)
	}
	if enabled && (job.Module == nil || !job.Module.Enabled) {
		return common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleNotEnabled)
	}
	if err := scheduler.ValidateCron(cronExpr); err != nil {
		return common.NewAPIError(http.StatusBadRequest, common.ErrScheduleCronInvalid)
	}
	if err := s.modRepo.UpdateScheduleJob(id, cronExpr, enabled); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.onReload != nil {
		s.onReload()
	}
	return nil
}

func (s *ScheduleService) BatchUpdateJobs(items []ScheduleBatchUpdateItem) error {
	for _, it := range items {
		job, err := s.modRepo.GetScheduleJob(it.ID)
		if err != nil {
			return common.NewAPIError(http.StatusNotFound, common.ErrScheduleTaskNotFound)
		}
		if it.Enabled && (job.Module == nil || !job.Module.Enabled) {
			return common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleNotEnabled)
		}
		if err := scheduler.ValidateCron(it.CronExpr); err != nil {
			return common.NewAPIError(http.StatusBadRequest, common.ErrScheduleCronInvalid)
		}
	}
	for _, it := range items {
		if err := s.modRepo.UpdateScheduleJob(it.ID, it.CronExpr, it.Enabled); err != nil {
			return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
	}
	if s.onReload != nil {
		s.onReload()
	}
	return nil
}

func (s *ScheduleService) TriggerJob(ctx context.Context, id uint) error {
	job, err := s.modRepo.GetScheduleJob(id)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrScheduleTaskNotFound)
	}
	if job.Module == nil || !job.Module.Enabled {
		return common.NewAPIError(http.StatusPreconditionFailed, common.ErrModuleNotEnabled)
	}
	kind := job.Module.Kind
	return s.dispatcher.ExecuteModuleTask(WithScheduleTrigger(ctx, "manual"), kind, job.ModuleID, job.TaskKey)
}

type ModuleOptionDTO struct {
	ID      string `json:"id"`
	NameKey string `json:"name_key"`
	Kind    string `json:"kind,omitempty"`
}

type ScheduleExecutionLogDTO struct {
	ID            uint       `json:"id"`
	ModuleID      string     `json:"module_id"`
	ModuleKind    string     `json:"module_kind"`
	ModuleNameKey string     `json:"module_name_key"`
	TaskKey       string     `json:"task_key"`
	TriggerType   string     `json:"trigger_type"`
	Status        string     `json:"status"`
	FetchedCount  int        `json:"fetched_count"`
	InsertedCount int        `json:"inserted_count"`
	DurationMS    int64      `json:"duration_ms"`
	ErrorMessage  string     `json:"error_message,omitempty"`
	StartedAt     time.Time  `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

type ScheduleHistoryResult struct {
	Items    []ScheduleExecutionLogDTO `json:"items"`
	Total    int64                     `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"page_size"`
	Modules  []ModuleOptionDTO         `json:"modules"`
	Tasks    []string                  `json:"tasks"`
}

func (s *ScheduleService) ListExecutionHistory(moduleID, taskKey, status string, page, pageSize int) (*ScheduleHistoryResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	logs, total, err := s.modRepo.ListScheduleExecutionLogs(moduleID, taskKey, status, page, pageSize)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	mods, _ := s.modRepo.ListByKind("")
	modNameMap := make(map[string]string, len(mods))
	modOptions := make([]ModuleOptionDTO, 0, len(mods))
	for _, m := range mods {
		modNameMap[m.ID] = m.NameKey
		if m.Kind == module.KindScraper {
			modOptions = append(modOptions, ModuleOptionDTO{
				ID:      m.ID,
				NameKey: m.NameKey,
				Kind:    m.Kind,
			})
		}
	}
	jobs, _ := s.modRepo.ListScheduleJobs()
	taskSeen := make(map[string]bool)
	taskList := make([]string, 0)
	for _, j := range jobs {
		if j.TaskKey != "" && !taskSeen[j.TaskKey] {
			taskSeen[j.TaskKey] = true
			taskList = append(taskList, j.TaskKey)
		}
	}

	items := make([]ScheduleExecutionLogDTO, 0, len(logs))
	for _, l := range logs {
		nameKey := modNameMap[l.ModuleID]
		if nameKey == "" {
			nameKey = l.ModuleID
		}
		items = append(items, ScheduleExecutionLogDTO{
			ID:            l.ID,
			ModuleID:      l.ModuleID,
			ModuleKind:    l.ModuleKind,
			ModuleNameKey: nameKey,
			TaskKey:       l.TaskKey,
			TriggerType:   l.TriggerType,
			Status:        l.Status,
			FetchedCount:  l.FetchedCount,
			InsertedCount: l.InsertedCount,
			DurationMS:    l.DurationMS,
			ErrorMessage:  l.ErrorMessage,
			StartedAt:     l.StartedAt,
			FinishedAt:    l.FinishedAt,
		})
	}
	return &ScheduleHistoryResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Modules:  modOptions,
		Tasks:    taskList,
	}, nil
}
