package repository

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ModuleRepository struct {
	db *gorm.DB
}

func NewModuleRepository(db *gorm.DB) *ModuleRepository {
	return &ModuleRepository{db: db}
}

func (r *ModuleRepository) SyncModule(mod module.Module, envReady bool, customNameKey, customDescKey string) error {
	meta := mod.Meta()
	schema := mod.ConfigSchema()
	tasks := mod.Tasks()
	now := time.Now().UTC()

	nameKey := "module." + meta.ID + ".name"
	if customNameKey != "" {
		nameKey = customNameKey
	}
	descKey := "module." + meta.ID + ".description"
	if customDescKey != "" {
		descKey = customDescKey
	}

	rt := strings.TrimSpace(meta.Runtime)
	if rt == "" {
		rt = "builtin"
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing model.Module
		err := tx.Where("id = ?", meta.ID).First(&existing).Error
		if err != nil {
			if err := tx.Model(&model.Module{}).Create(map[string]any{
				"id":              meta.ID,
				"kind":            meta.Kind,
				"source":          meta.Source,
				"runtime":         rt,
				"name_key":        nameKey,
				"description_key": descKey,
				"version":         meta.Version,
				"author":          meta.Author,
				"enabled":         false,
				"env_ready":       envReady,
				"created_at":      now,
				"updated_at":      now,
			}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&model.Module{}).Where("id = ?", meta.ID).Updates(map[string]any{
				"kind":            meta.Kind,
				"source":          meta.Source,
				"runtime":         rt,
				"name_key":        nameKey,
				"description_key": descKey,
				"version":         meta.Version,
				"author":          meta.Author,
				"env_ready":       envReady,
				"updated_at":      now,
			}).Error; err != nil {
				return err
			}
		}

		if meta.Kind == module.KindScraper {
			_ = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.NewspaperModuleConfig{
				ModuleID:             meta.ID,
				Visible:              true,
				LookbackDaysOverride: 0,
				MaxItemsOverride:     0,
				SortOrder:            0,
				UpdatedAt:            now,
			}).Error
		}

		for _, field := range schema {
			var cfgRec model.ModuleConfig
			err := tx.Where("module_id = ? AND config_key = ?", meta.ID, field.Key).First(&cfgRec).Error
			isArray := field.Type == "array"
			if err != nil {
				cfgRec = model.ModuleConfig{
					ModuleID:    meta.ID,
					ConfigKey:   field.Key,
					ScalarValue: field.DefaultValue,
					IsArray:     isArray,
					UpdatedAt:   now,
				}
				if err := tx.Create(&cfgRec).Error; err != nil {
					return err
				}
				if isArray {
					for idx, itemVal := range field.DefaultItems {
						if err := tx.Create(&model.ModuleConfigItem{
							ModuleConfigID: cfgRec.ID,
							ItemOrder:      idx,
							ItemValue:      itemVal,
						}).Error; err != nil {
							return err
						}
					}
				}
			} else if cfgRec.IsArray != isArray {
				if err := tx.Model(&model.ModuleConfig{}).Where("id = ?", cfgRec.ID).Updates(map[string]any{
					"is_array":   isArray,
					"updated_at": now,
				}).Error; err != nil {
					return err
				}
			}
		}

		if meta.Kind != module.KindPush {
			for _, t := range tasks {
				taskNameKey := fmt.Sprintf("module.%s.task.%s.name", meta.ID, t.Key)
				taskDescKey := fmt.Sprintf("module.%s.task.%s.desc", meta.ID, t.Key)
				var job model.ScheduleJob
				if err := tx.Where("module_id = ? AND task_key = ?", meta.ID, t.Key).First(&job).Error; err != nil {
					cronExpr := t.DefaultCron
					if cronExpr == "" {
						cronExpr = "0 */2 * * *"
					}
					job = model.ScheduleJob{
						ModuleID:       meta.ID,
						TaskKey:        t.Key,
						NameKey:        taskNameKey,
						DescriptionKey: taskDescKey,
						CronExpr:       cronExpr,
						Enabled:        t.DefaultEnabled,
						LastStatus:     "idle",
						CreatedAt:      now,
						UpdatedAt:      now,
					}
					if err := tx.Create(&job).Error; err != nil {
						return err
					}
				} else {
					_ = tx.Model(&model.ScheduleJob{}).Where("id = ?", job.ID).Updates(map[string]any{
						"name_key":        taskNameKey,
						"description_key": taskDescKey,
					}).Error
				}
			}
		}

		return nil
	})
}

func (r *ModuleRepository) ListByKind(kind string) ([]model.Module, error) {
	var list []model.Module
	q := r.db.Model(&model.Module{}).Preload("Proxy")
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	err := q.Order("source ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *ModuleRepository) DeleteModuleCascade(moduleID string) error {
	id := strings.TrimSpace(moduleID)
	if id == "" {
		return nil
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if tx.Migrator().HasTable(&model.ModuleConfigItem{}) && tx.Migrator().HasTable(&model.ModuleConfig{}) {
			sub := tx.Model(&model.ModuleConfig{}).Select("id").Where("module_id = ?", id)
			if err := tx.Where("module_config_id IN (?)", sub).Delete(&model.ModuleConfigItem{}).Error; err != nil {
				return err
			}
		}
		for _, spec := range []struct {
			model any
			col   string
		}{
			{&model.ScheduleJob{}, "module_id"},
			{&model.RoleModuleAccess{}, "module_id"},
			{&model.NewspaperModuleTag{}, "module_id"},
			{&model.NewspaperModuleConfig{}, "module_id"},
			{&model.ModuleClassificationConfig{}, "module_id"},
			{&model.ClassificationTask{}, "module_id"},
			{&model.UserPushChannel{}, "push_module_id"},
			{&model.UserPushSourceTag{}, "scraper_module_id"},
			{&model.UserPushSource{}, "scraper_module_id"},
			{&model.ModuleConfig{}, "module_id"},
		} {
			if tx.Migrator().HasTable(spec.model) {
				if err := tx.Where(spec.col+" = ?", id).Delete(spec.model).Error; err != nil {
					return err
				}
			}
		}
		if tx.Migrator().HasTable(&model.ScraperResult{}) {
			if err := tx.Where("module_id = ?", id).Delete(&model.ScraperResult{}).Error; err != nil {
				return err
			}
		}
		return tx.Where("id = ?", id).Delete(&model.Module{}).Error
	})
}

func (r *ModuleRepository) ReconcileMissingModules(loadedIDs map[string]bool) error {
	var mods []model.Module
	if err := r.db.Find(&mods).Error; err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, m := range mods {
		if loadedIDs[m.ID] {
			continue
		}
		if m.Source == model.ModuleSourceExternal {
			if err := r.DeleteModuleCascade(m.ID); err != nil {
				return err
			}
			continue
		}
		if m.Source == model.ModuleSourceBuiltin || m.Enabled {
			if err := r.db.Model(&model.Module{}).Where("id = ?", m.ID).Updates(map[string]any{
				"source":     model.ModuleSourceExternal,
				"enabled":    false,
				"updated_at": now,
			}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *ModuleRepository) GetByID(id string) (*model.Module, error) {
	var m model.Module
	if err := r.db.Preload("Proxy").Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ModuleRepository) SetProxyID(id string, proxyID *uint) error {
	var val any
	if proxyID != nil && *proxyID > 0 {
		val = *proxyID
	}
	return r.db.Model(&model.Module{}).Where("id = ?", id).Updates(map[string]any{
		"proxy_id":   val,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *ModuleRepository) SetTimeoutSeconds(id string, timeoutSeconds *int) error {
	var val any
	if timeoutSeconds != nil && *timeoutSeconds > 0 {
		v := *timeoutSeconds
		val = v
	}
	return r.db.Model(&model.Module{}).Where("id = ?", id).Updates(map[string]any{
		"timeout_seconds": val,
		"updated_at":      time.Now().UTC(),
	}).Error
}

func (r *ModuleRepository) SetEnabled(id string, enabled bool) error {
	return r.db.Model(&model.Module{}).Where("id = ?", id).Updates(map[string]any{
		"enabled":    enabled,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *ModuleRepository) SetEnvReady(id string, ready bool) error {
	return r.db.Model(&model.Module{}).Where("id = ?", id).Updates(map[string]any{
		"env_ready":  ready,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *ModuleRepository) CountEnabled() (int64, error) {
	var cnt int64
	err := r.db.Model(&model.Module{}).Where("enabled = ?", true).Count(&cnt).Error
	return cnt, err
}

func (r *ModuleRepository) CountEnabledByKind(kind string) (int64, error) {
	var cnt int64
	err := r.db.Model(&model.Module{}).Where("enabled = ? AND kind = ?", true, kind).Count(&cnt).Error
	return cnt, err
}

func (r *ModuleRepository) GetConfigRows(moduleID string) ([]model.ModuleConfig, error) {
	var rows []model.ModuleConfig
	err := r.db.Preload("Items", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("item_order ASC, id ASC")
	}).Where("module_id = ?", moduleID).Order("id ASC").Find(&rows).Error
	return rows, err
}

func (r *ModuleRepository) SaveConfigValues(moduleID string, schema []module.ConfigFieldSpec, payload map[string]any) error {
	specMap := make(map[string]module.ConfigFieldSpec, len(schema))
	for _, s := range schema {
		specMap[s.Key] = s
	}
	now := time.Now().UTC()

	return r.db.Transaction(func(tx *gorm.DB) error {
		for key, rawVal := range payload {
			spec, ok := specMap[key]
			if !ok {
				continue
			}

			var cfgRec model.ModuleConfig
			err := tx.Where("module_id = ? AND config_key = ?", moduleID, key).First(&cfgRec).Error
			if err != nil {
				cfgRec = model.ModuleConfig{
					ModuleID:  moduleID,
					ConfigKey: key,
					IsArray:   spec.Type == "array",
					UpdatedAt: now,
				}
				if err := tx.Create(&cfgRec).Error; err != nil {
					return err
				}
			}

			if spec.Type == "array" {
				if err := tx.Where("module_config_id = ?", cfgRec.ID).Delete(&model.ModuleConfigItem{}).Error; err != nil {
					return err
				}
				items := coerceStringSlice(rawVal)
				order := 0
				for _, itemVal := range items {
					trimmed := strings.TrimSpace(itemVal)
					if trimmed == "" {
						continue
					}
					if err := tx.Create(&model.ModuleConfigItem{
						ModuleConfigID: cfgRec.ID,
						ItemOrder:      order,
						ItemValue:      trimmed,
					}).Error; err != nil {
						return err
					}
					order++
				}
				if err := tx.Model(&model.ModuleConfig{}).Where("id = ?", cfgRec.ID).Updates(map[string]any{
					"is_array":     true,
					"scalar_value": "",
					"updated_at":   now,
				}).Error; err != nil {
					return err
				}
				continue
			}

			strVal := coerceScalarString(rawVal)
			if spec.Secret && strVal == "********" {
				continue
			}
			if err := tx.Model(&model.ModuleConfig{}).Where("id = ?", cfgRec.ID).Updates(map[string]any{
				"is_array":     false,
				"scalar_value": strVal,
				"updated_at":   now,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ModuleRepository) ListScheduleJobs() ([]model.ScheduleJob, error) {
	var jobs []model.ScheduleJob
	err := r.db.Preload("Module").Order("module_id ASC, id ASC").Find(&jobs).Error
	return jobs, err
}

func (r *ModuleRepository) GetScheduleJob(id uint) (*model.ScheduleJob, error) {
	var job model.ScheduleJob
	if err := r.db.Preload("Module").Where("id = ?", id).First(&job).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *ModuleRepository) GetScheduleJobByKey(moduleID, taskKey string) (*model.ScheduleJob, error) {
	var job model.ScheduleJob
	if err := r.db.Preload("Module").Where("module_id = ? AND task_key = ?", moduleID, taskKey).First(&job).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *ModuleRepository) ListJobsByModule(moduleID string) ([]model.ScheduleJob, error) {
	var jobs []model.ScheduleJob
	err := r.db.Where("module_id = ?", moduleID).Order("id ASC").Find(&jobs).Error
	return jobs, err
}

func (r *ModuleRepository) UpdateScheduleJob(id uint, cronExpr string, enabled bool) error {
	return r.db.Model(&model.ScheduleJob{}).Where("id = ?", id).Updates(map[string]any{
		"cron_expr":  cronExpr,
		"enabled":    enabled,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *ModuleRepository) RecordScheduleRun(moduleID, taskKey, status, errMsg string) error {
	now := time.Now().UTC()
	return r.db.Model(&model.ScheduleJob{}).
		Where("module_id = ? AND task_key = ?", moduleID, taskKey).
		Updates(map[string]any{
			"last_run_at": now,
			"last_status": status,
			"last_error":  errMsg,
			"updated_at":  now,
		}).Error
}

func (r *ModuleRepository) CreateScheduleExecutionLog(logEntry *model.ScheduleExecutionLog) error {
	if logEntry == nil {
		return nil
	}
	return r.db.Create(logEntry).Error
}

func (r *ModuleRepository) ListScheduleExecutionLogs(moduleID, taskKey, status string, page, pageSize int) ([]model.ScheduleExecutionLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	q := r.db.Model(&model.ScheduleExecutionLog{})
	if moduleID != "" {
		q = q.Where("module_id = ?", moduleID)
	}
	if taskKey != "" {
		q = q.Where("task_key = ?", taskKey)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ScheduleExecutionLog
	err := q.Order("started_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

type DBConfigAccessor struct {
	specs     map[string]module.ConfigFieldSpec
	rows      map[string]model.ModuleConfig
	sysConfig map[string]string
}

func NewDBConfigAccessor(schema []module.ConfigFieldSpec, rows []model.ModuleConfig, sysConfig map[string]string) *DBConfigAccessor {
	specMap := make(map[string]module.ConfigFieldSpec, len(schema))
	for _, s := range schema {
		specMap[s.Key] = s
	}
	rowMap := make(map[string]model.ModuleConfig, len(rows))
	for _, row := range rows {
		rowMap[row.ConfigKey] = row
	}
	return &DBConfigAccessor{
		specs:     specMap,
		rows:      rowMap,
		sysConfig: sysConfig,
	}
}

func NewMemoryConfigAccessor(schema []module.ConfigFieldSpec, overrides map[string]any, fallbackRows []model.ModuleConfig, sysConfig map[string]string) *DBConfigAccessor {
	base := NewDBConfigAccessor(schema, fallbackRows, sysConfig)
	for _, s := range schema {
		rawVal, ok := overrides[s.Key]
		if !ok {
			continue
		}
		if s.Secret && coerceScalarString(rawVal) == "********" {
			continue
		}
		row := base.rows[s.Key]
		row.ConfigKey = s.Key
		if s.Type == "array" {
			row.IsArray = true
			items := coerceStringSlice(rawVal)
			row.Items = make([]model.ModuleConfigItem, 0, len(items))
			for idx, v := range items {
				if trimmed := strings.TrimSpace(v); trimmed != "" {
					row.Items = append(row.Items, model.ModuleConfigItem{ItemOrder: idx, ItemValue: trimmed})
				}
			}
		} else {
			row.IsArray = false
			row.ScalarValue = coerceScalarString(rawVal)
		}
		base.rows[s.Key] = row
	}
	if rawVal, ok := overrides["test_recipient"]; ok {
		base.rows["test_recipient"] = model.ModuleConfig{
			ConfigKey:   "test_recipient",
			ScalarValue: coerceScalarString(rawVal),
		}
	}
	if rawVal, ok := overrides["install_check"]; ok {
		base.rows["install_check"] = model.ModuleConfig{
			ConfigKey:   "install_check",
			ScalarValue: coerceScalarString(rawVal),
		}
	}
	return base
}

func (a *DBConfigAccessor) GetString(key string) string {
	if r, ok := a.rows[key]; ok {
		return r.ScalarValue
	}
	if s, ok := a.specs[key]; ok {
		return s.DefaultValue
	}
	return ""
}

func (a *DBConfigAccessor) GetInt(key string, fallback int) int {
	val := a.GetString(key)
	if val != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return n
		}
	}
	return fallback
}

func (a *DBConfigAccessor) GetBool(key string) bool {
	v := strings.ToLower(strings.TrimSpace(a.GetString(key)))
	return v == "true" || v == "1"
}

func (a *DBConfigAccessor) GetStringSlice(key string) []string {
	if r, ok := a.rows[key]; ok {
		if len(r.Items) > 0 {
			out := make([]string, 0, len(r.Items))
			for _, it := range r.Items {
				out = append(out, it.ItemValue)
			}
			return out
		}
		if r.IsArray {
			return []string{}
		}
		if strings.TrimSpace(r.ScalarValue) != "" {
			lines := strings.Split(r.ScalarValue, "\n")
			out := make([]string, 0, len(lines))
			for _, l := range lines {
				if t := strings.TrimSpace(l); t != "" {
					out = append(out, t)
				}
			}
			return out
		}
	}
	if s, ok := a.specs[key]; ok && len(s.DefaultItems) > 0 {
		out := make([]string, len(s.DefaultItems))
		copy(out, s.DefaultItems)
		return out
	}
	return nil
}

func (a *DBConfigAccessor) RawMap() map[string]any {
	out := make(map[string]any, len(a.specs))
	for key, spec := range a.specs {
		switch spec.Type {
		case "array":
			out[key] = a.GetStringSlice(key)
		case "int":
			out[key] = a.GetInt(key, 0)
		case "bool", "boolean":
			out[key] = a.GetBool(key)
		default:
			out[key] = a.GetString(key)
		}
	}
	if r, ok := a.rows["install_check"]; ok && strings.EqualFold(strings.TrimSpace(r.ScalarValue), "true") {
		out["install_check"] = true
	}
	return out
}

func (a *DBConfigAccessor) GetSystemConfig(key string) string {
	return a.sysConfig[key]
}

func coerceScalarString(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func coerceStringSlice(v any) []string {
	if v == nil {
		return nil
	}
	switch arr := v.(type) {
	case []string:
		return arr
	case []any:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			out = append(out, coerceScalarString(item))
		}
		return out
	case string:
		lines := strings.Split(arr, "\n")
		out := make([]string, 0, len(lines))
		for _, l := range lines {
			if t := strings.TrimSpace(l); t != "" {
				out = append(out, t)
			}
		}
		return out
	default:
		return nil
	}
}
