package repository

import (
	"encoding/json"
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
			isArray := module.IsArrayFieldType(field.Type)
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
				if baseKey := strings.TrimSuffix(key, "__options"); baseKey != key {
					if parentSpec, hasParent := specMap[baseKey]; hasParent && hasLinkedSubConfigs(parentSpec) {
						if err := saveOptionConfigsValue(tx, moduleID, key, parentSpec, rawVal, now); err != nil {
							return err
						}
					}
				}
				continue
			}

			var cfgRec model.ModuleConfig
			err := tx.Where("module_id = ? AND config_key = ?", moduleID, key).First(&cfgRec).Error
			if err != nil {
				cfgRec = model.ModuleConfig{
					ModuleID:  moduleID,
					ConfigKey: key,
					IsArray:   module.IsArrayFieldType(spec.Type),
					UpdatedAt: now,
				}
				if err := tx.Create(&cfgRec).Error; err != nil {
					return err
				}
			}

			if module.IsArrayFieldType(spec.Type) {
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
		if module.IsArrayFieldType(s.Type) {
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
	for _, s := range schema {
		if !hasLinkedSubConfigs(s) {
			continue
		}
		optKey := module.OptionConfigKey(s.Key)
		rawOpt, ok := overrides[optKey]
		if !ok {
			continue
		}
		var prevMap map[string]map[string]any
		if prevRow, hasPrev := base.rows[optKey]; hasPrev && strings.TrimSpace(prevRow.ScalarValue) != "" {
			_ = json.Unmarshal([]byte(prevRow.ScalarValue), &prevMap)
		}
		merged := normalizeOptionConfigsMap(s, rawOpt, prevMap)
		encoded, err := json.Marshal(merged)
		if err == nil {
			base.rows[optKey] = model.ModuleConfig{
				ConfigKey:   optKey,
				ScalarValue: string(encoded),
			}
		}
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

func (a *DBConfigAccessor) GetOptionConfigs(key string) map[string]map[string]any {
	s, ok := a.specs[key]
	if !ok || !hasLinkedSubConfigs(s) {
		return nil
	}
	row, hasRow := a.rows[module.OptionConfigKey(key)]
	if !hasRow || strings.TrimSpace(row.ScalarValue) == "" {
		return nil
	}
	var parsed map[string]map[string]any
	if err := json.Unmarshal([]byte(row.ScalarValue), &parsed); err != nil {
		return nil
	}
	return typeOptionConfigsMap(s, parsed)
}

func (a *DBConfigAccessor) RawMap() map[string]any {
	out := make(map[string]any, len(a.specs))
	for key, spec := range a.specs {
		switch spec.Type {
		case "array", "multiselect":
			out[key] = a.GetStringSlice(key)
		case "int":
			out[key] = a.GetInt(key, 0)
		case "bool", "boolean":
			out[key] = a.GetBool(key)
		default:
			out[key] = a.GetString(key)
		}
		if hasLinkedSubConfigs(spec) {
			if opts := a.GetOptionConfigs(key); len(opts) > 0 {
				out[module.OptionConfigKey(key)] = opts
			}
		}
	}
	if r, ok := a.rows["install_check"]; ok && strings.EqualFold(strings.TrimSpace(r.ScalarValue), "true") {
		out["install_check"] = true
	}
	return out
}

func hasLinkedSubConfigs(spec module.ConfigFieldSpec) bool {
	return len(spec.ItemConfigs) > 0 || len(spec.OptionConfigs) > 0
}

func subSpecMapForOption(spec module.ConfigFieldSpec, optionVal string) map[string]module.ConfigFieldSpec {
	out := make(map[string]module.ConfigFieldSpec)
	for _, sub := range spec.ItemConfigs {
		out[sub.Key] = sub
	}
	if specific, ok := spec.OptionConfigs[optionVal]; ok {
		for _, sub := range specific {
			out[sub.Key] = sub
		}
	}
	return out
}

func normalizeOptionConfigsMap(spec module.ConfigFieldSpec, rawVal any, prevMap map[string]map[string]any) map[string]map[string]any {
	inputMap, ok := rawVal.(map[string]any)
	if !ok {
		return map[string]map[string]any{}
	}
	out := make(map[string]map[string]any, len(inputMap))
	for optKey, rawSub := range inputMap {
		subInput, ok := rawSub.(map[string]any)
		if !ok {
			continue
		}
		subSpecs := subSpecMapForOption(spec, optKey)
		if len(subSpecs) == 0 {
			continue
		}
		prevSub := prevMap[optKey]
		cleanSub := make(map[string]any, len(subInput))
		for k, v := range subInput {
			subSpec, exists := subSpecs[k]
			if !exists {
				continue
			}
			if module.IsArrayFieldType(subSpec.Type) {
				cleanSub[k] = coerceStringSlice(v)
				continue
			}
			str := coerceScalarString(v)
			if (subSpec.Secret || subSpec.Type == "password") && str == "********" {
				if prevSub != nil {
					if oldVal, hadOld := prevSub[k]; hadOld {
						cleanSub[k] = oldVal
					}
				}
				continue
			}
			switch subSpec.Type {
			case "bool", "boolean":
				cleanSub[k] = strings.EqualFold(strings.TrimSpace(str), "true") || strings.TrimSpace(str) == "1"
			default:
				cleanSub[k] = str
			}
		}
		if len(cleanSub) > 0 {
			out[optKey] = cleanSub
		}
	}
	return out
}

func typeOptionConfigsMap(spec module.ConfigFieldSpec, stored map[string]map[string]any) map[string]map[string]any {
	if len(stored) == 0 {
		return nil
	}
	out := make(map[string]map[string]any, len(stored))
	for optKey, rawSub := range stored {
		subSpecs := subSpecMapForOption(spec, optKey)
		typed := make(map[string]any)
		for k, subSpec := range subSpecs {
			rawVal, exists := rawSub[k]
			if !exists {
				switch subSpec.Type {
				case "array", "multiselect":
					if len(subSpec.DefaultItems) > 0 {
						cp := make([]string, len(subSpec.DefaultItems))
						copy(cp, subSpec.DefaultItems)
						typed[k] = cp
					}
				case "bool", "boolean":
					typed[k] = subSpec.DefaultValue == "true" || subSpec.DefaultValue == "1"
				case "int":
					if n, err := strconv.Atoi(strings.TrimSpace(subSpec.DefaultValue)); err == nil {
						typed[k] = n
					} else {
						typed[k] = 0
					}
				default:
					if subSpec.DefaultValue != "" {
						typed[k] = subSpec.DefaultValue
					}
				}
				continue
			}
			switch subSpec.Type {
			case "array", "multiselect":
				typed[k] = coerceStringSlice(rawVal)
			case "bool", "boolean":
				s := strings.ToLower(strings.TrimSpace(coerceScalarString(rawVal)))
				typed[k] = s == "true" || s == "1"
			case "int":
				if n, err := strconv.Atoi(strings.TrimSpace(coerceScalarString(rawVal))); err == nil {
					typed[k] = n
				} else {
					typed[k] = 0
				}
			default:
				typed[k] = coerceScalarString(rawVal)
			}
		}
		if len(typed) > 0 {
			out[optKey] = typed
		}
	}
	return out
}

// MaskOptionConfigsJSON parses a stored option-configs JSON payload and masks secret/password sub-fields.
func MaskOptionConfigsJSON(spec module.ConfigFieldSpec, rawJSON string) map[string]map[string]any {
	if strings.TrimSpace(rawJSON) == "" || !hasLinkedSubConfigs(spec) {
		return nil
	}
	var parsed map[string]map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &parsed); err != nil {
		return nil
	}
	out := make(map[string]map[string]any, len(parsed))
	for optKey, rawSub := range parsed {
		subSpecs := subSpecMapForOption(spec, optKey)
		masked := make(map[string]any, len(rawSub))
		for k, v := range rawSub {
			subSpec, ok := subSpecs[k]
			if !ok {
				continue
			}
			if (subSpec.Secret || subSpec.Type == "password") && strings.TrimSpace(coerceScalarString(v)) != "" {
				masked[k] = "********"
			} else if module.IsArrayFieldType(subSpec.Type) {
				masked[k] = coerceStringSlice(v)
			} else if subSpec.Type == "bool" || subSpec.Type == "boolean" {
				s := strings.ToLower(strings.TrimSpace(coerceScalarString(v)))
				masked[k] = s == "true" || s == "1"
			} else {
				masked[k] = coerceScalarString(v)
			}
		}
		if len(masked) > 0 {
			out[optKey] = masked
		}
	}
	return out
}

func saveOptionConfigsValue(tx *gorm.DB, moduleID, optConfigKey string, parentSpec module.ConfigFieldSpec, rawVal any, now time.Time) error {
	var cfgRec model.ModuleConfig
	err := tx.Where("module_id = ? AND config_key = ?", moduleID, optConfigKey).First(&cfgRec).Error
	var prevMap map[string]map[string]any
	if err == nil && strings.TrimSpace(cfgRec.ScalarValue) != "" {
		_ = json.Unmarshal([]byte(cfgRec.ScalarValue), &prevMap)
	}
	cleaned := normalizeOptionConfigsMap(parentSpec, rawVal, prevMap)
	encoded, mErr := json.Marshal(cleaned)
	if mErr != nil {
		return mErr
	}
	if err != nil {
		return tx.Create(&model.ModuleConfig{
			ModuleID:    moduleID,
			ConfigKey:   optConfigKey,
			ScalarValue: string(encoded),
			IsArray:     false,
			UpdatedAt:   now,
		}).Error
	}
	return tx.Model(&model.ModuleConfig{}).Where("id = ?", cfgRec.ID).Updates(map[string]any{
		"is_array":     false,
		"scalar_value": string(encoded),
		"updated_at":   now,
	}).Error
}

func (a *DBConfigAccessor) GetSystemConfig(key string) string {
	return a.sysConfig[key]
}

// NormalizeScopedConfigValues validates and normalizes a per-user/per-channel config map
// against schema, preserving existing secret values when masked ("********") or omitted.
func NormalizeScopedConfigValues(schema []module.ConfigFieldSpec, raw map[string]any, prevJSON string) (string, error) {
	if len(schema) == 0 {
		if len(raw) == 0 {
			return "", nil
		}
		b, err := json.Marshal(raw)
		return string(b), err
	}
	prevMap := make(map[string]any)
	if strings.TrimSpace(prevJSON) != "" {
		_ = json.Unmarshal([]byte(prevJSON), &prevMap)
	}
	clean := make(map[string]any, len(schema))
	for _, spec := range schema {
		isSecret := spec.Secret || spec.Type == "password"
		if raw != nil {
			if rawVal, exists := raw[spec.Key]; exists {
				if module.IsArrayFieldType(spec.Type) {
					items := coerceStringSlice(rawVal)
					trimmed := make([]string, 0, len(items))
					for _, it := range items {
						if t := strings.TrimSpace(it); t != "" {
							trimmed = append(trimmed, t)
						}
					}
					clean[spec.Key] = trimmed
				} else {
					str := coerceScalarString(rawVal)
					if isSecret && str == "********" {
						if oldVal, hadOld := prevMap[spec.Key]; hadOld {
							clean[spec.Key] = oldVal
						}
					} else if spec.Type == "bool" || spec.Type == "boolean" {
						s := strings.ToLower(strings.TrimSpace(str))
						clean[spec.Key] = s == "true" || s == "1"
					} else {
						clean[spec.Key] = str
					}
				}
			} else if isSecret {
				if oldVal, hadOld := prevMap[spec.Key]; hadOld {
					clean[spec.Key] = oldVal
				}
			}
		} else if isSecret {
			if oldVal, hadOld := prevMap[spec.Key]; hadOld {
				clean[spec.Key] = oldVal
			}
		}

		if hasLinkedSubConfigs(spec) {
			optKey := module.OptionConfigKey(spec.Key)
			var prevOptMap map[string]map[string]any
			if rawPrevOpt, hadPrev := prevMap[optKey]; hadPrev && rawPrevOpt != nil {
				if b, err := json.Marshal(rawPrevOpt); err == nil {
					_ = json.Unmarshal(b, &prevOptMap)
				}
			}
			if raw != nil {
				if rawOpt, hasOpt := raw[optKey]; hasOpt {
					normalized := normalizeOptionConfigsMap(spec, rawOpt, prevOptMap)
					if len(normalized) > 0 {
						clean[optKey] = normalized
					}
					continue
				}
			}
			if len(prevOptMap) > 0 {
				clean[optKey] = prevOptMap
			}
		}
	}
	if len(clean) == 0 {
		return "", nil
	}
	b, err := json.Marshal(clean)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// MaskScopedConfigJSON parses a stored per-user/per-channel config JSON blob and masks
// secret/password fields for safe API responses.
func MaskScopedConfigJSON(schema []module.ConfigFieldSpec, rawJSON string) map[string]any {
	stored := make(map[string]any)
	if strings.TrimSpace(rawJSON) != "" {
		_ = json.Unmarshal([]byte(rawJSON), &stored)
	}
	out := make(map[string]any, len(schema))
	for _, spec := range schema {
		isSecret := spec.Secret || spec.Type == "password"
		rawVal, exists := stored[spec.Key]
		if !exists {
			if module.IsArrayFieldType(spec.Type) {
				if len(spec.DefaultItems) > 0 {
					cp := make([]string, len(spec.DefaultItems))
					copy(cp, spec.DefaultItems)
					out[spec.Key] = cp
				} else {
					out[spec.Key] = []string{}
				}
			} else if spec.Type == "bool" || spec.Type == "boolean" {
				out[spec.Key] = spec.DefaultValue == "true" || spec.DefaultValue == "1"
			} else if isSecret && spec.DefaultValue != "" {
				out[spec.Key] = "********"
			} else {
				out[spec.Key] = spec.DefaultValue
			}
		} else if module.IsArrayFieldType(spec.Type) {
			items := coerceStringSlice(rawVal)
			if items == nil {
				items = []string{}
			}
			out[spec.Key] = items
		} else if spec.Type == "bool" || spec.Type == "boolean" {
			s := strings.ToLower(strings.TrimSpace(coerceScalarString(rawVal)))
			out[spec.Key] = s == "true" || s == "1"
		} else if isSecret {
			if strings.TrimSpace(coerceScalarString(rawVal)) != "" {
				out[spec.Key] = "********"
			} else {
				out[spec.Key] = ""
			}
		} else {
			out[spec.Key] = coerceScalarString(rawVal)
		}

		if hasLinkedSubConfigs(spec) {
			optKey := module.OptionConfigKey(spec.Key)
			if rawOpt, hasOpt := stored[optKey]; hasOpt && rawOpt != nil {
				if b, err := json.Marshal(rawOpt); err == nil {
					if masked := MaskOptionConfigsJSON(spec, string(b)); len(masked) > 0 {
						out[optKey] = masked
					}
				}
			}
		}
	}
	return out
}

// DecodeScopedConfigJSON parses a stored per-user/per-channel config JSON blob into typed
// runtime values (with real decrypted secrets) ready for module Push execution.
func DecodeScopedConfigJSON(schema []module.ConfigFieldSpec, rawJSON string) map[string]any {
	stored := make(map[string]any)
	if strings.TrimSpace(rawJSON) != "" {
		_ = json.Unmarshal([]byte(rawJSON), &stored)
	}
	if len(schema) == 0 {
		return stored
	}
	out := make(map[string]any, len(schema))
	for _, spec := range schema {
		rawVal, exists := stored[spec.Key]
		if !exists {
			switch spec.Type {
			case "array", "multiselect":
				if len(spec.DefaultItems) > 0 {
					cp := make([]string, len(spec.DefaultItems))
					copy(cp, spec.DefaultItems)
					out[spec.Key] = cp
				} else {
					out[spec.Key] = []string{}
				}
			case "bool", "boolean":
				out[spec.Key] = spec.DefaultValue == "true" || spec.DefaultValue == "1"
			case "int":
				if n, err := strconv.Atoi(strings.TrimSpace(spec.DefaultValue)); err == nil {
					out[spec.Key] = n
				} else {
					out[spec.Key] = 0
				}
			default:
				out[spec.Key] = spec.DefaultValue
			}
		} else {
			switch spec.Type {
			case "array", "multiselect":
				items := coerceStringSlice(rawVal)
				if items == nil {
					items = []string{}
				}
				out[spec.Key] = items
			case "bool", "boolean":
				s := strings.ToLower(strings.TrimSpace(coerceScalarString(rawVal)))
				out[spec.Key] = s == "true" || s == "1"
			case "int":
				if n, err := strconv.Atoi(strings.TrimSpace(coerceScalarString(rawVal))); err == nil {
					out[spec.Key] = n
				} else {
					out[spec.Key] = 0
				}
			default:
				out[spec.Key] = coerceScalarString(rawVal)
			}
		}
		if hasLinkedSubConfigs(spec) {
			optKey := module.OptionConfigKey(spec.Key)
			if rawOpt, hasOpt := stored[optKey]; hasOpt && rawOpt != nil {
				var optMap map[string]map[string]any
				if b, err := json.Marshal(rawOpt); err == nil {
					if json.Unmarshal(b, &optMap) == nil {
						if typed := typeOptionConfigsMap(spec, optMap); len(typed) > 0 {
							out[optKey] = typed
						}
					}
				}
			}
		}
	}
	return out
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
