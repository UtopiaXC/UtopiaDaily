package module

import (
	"context"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
)

const (
	KindScraper = "scraper"
	KindPush    = "push"

	SourceBuiltIn  = "default"
	SourceExternal = "external"
)

var DefaultVersion = "0.0.1"

type Metadata struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Source   string `json:"source"`
	Runtime  string `json:"runtime,omitempty"`
	Version  string `json:"version"`
	Author   string `json:"author"`
	EntryDir string `json:"entry_dir,omitempty"`
}

type FieldActionSpec struct {
	Key         string `json:"key"`
	Type        string `json:"type,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Variant     string `json:"variant,omitempty"`
	Action      string `json:"action,omitempty"`
	ResultMode  string `json:"result_mode,omitempty"`
	TargetField string `json:"target_field,omitempty"`
	PollAction  string `json:"poll_action,omitempty"`
	UIEntry     string `json:"ui_entry,omitempty"`
	Height      string `json:"height,omitempty"`
}

type ModuleActionSpec struct {
	Key         string `json:"key"`
	Slot        string `json:"slot,omitempty"`
	Type        string `json:"type,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Variant     string `json:"variant,omitempty"`
	Action      string `json:"action,omitempty"`
	ResultMode  string `json:"result_mode,omitempty"`
	TargetField string `json:"target_field,omitempty"`
	PollAction  string `json:"poll_action,omitempty"`
	UIEntry     string `json:"ui_entry,omitempty"`
	Height      string `json:"height,omitempty"`
}

type FieldConditionSpec struct {
	Field    string               `json:"field,omitempty"`
	Operator string               `json:"operator,omitempty"`
	Value    any                  `json:"value,omitempty"`
	Values   []any                `json:"values,omitempty"`
	All      []FieldConditionSpec `json:"all,omitempty"`
	Any      []FieldConditionSpec `json:"any,omitempty"`
}

type ConfigFieldSpec struct {
	Key              string                       `json:"key"`
	Type             string                       `json:"type"`
	DefaultValue     string                       `json:"default_value,omitempty"`
	DefaultItems     []string                     `json:"default_items,omitempty"`
	Options          []string                     `json:"options,omitempty"`
	Suggestions      []string                     `json:"suggestions,omitempty"`
	SuggestAction    string                       `json:"suggest_action,omitempty"`
	VisibleWhen      *FieldConditionSpec          `json:"visible_when,omitempty"`
	ItemConfigs      []ConfigFieldSpec            `json:"item_configs,omitempty"`
	OptionConfigs    map[string][]ConfigFieldSpec `json:"option_configs,omitempty"`
	Secret           bool                         `json:"secret,omitempty"`
	OverrideSystem   bool                         `json:"override_system,omitempty"`
	DefaultFrom      string                       `json:"default_from,omitempty"`
	DisplaySeparator string                       `json:"display_separator,omitempty"`
	ResolveAction    string                       `json:"resolve_action,omitempty"`
	Actions          []FieldActionSpec            `json:"actions,omitempty"`
	SortOrder        int                          `json:"sort_order"`
}

// IsArrayFieldType returns true when a config field stores a multi-value string slice.
func IsArrayFieldType(fieldType string) bool {
	return fieldType == "array" || fieldType == "multiselect"
}

// OptionConfigKey returns the companion config key storing per-option linked settings.
func OptionConfigKey(fieldKey string) string {
	return fieldKey + "__options"
}

type TaskSpec struct {
	Key            string `json:"key"`
	DefaultCron    string `json:"default_cron"`
	DefaultEnabled bool   `json:"default_enabled"`
}

type ScrapedMedia struct {
	Type string
	URL  string
}

type ScrapedQuotation struct {
	Author  string
	Content string
	URL     string
}

type ScrapedItem struct {
	Title       string
	Summary     string
	Content     string
	ContentType string
	RenderType  string
	SourceName  string
	Author      string
	ExternalURL string
	PublishedAt time.Time
	Fingerprint string
	Media       []ScrapedMedia
	Quotation   *ScrapedQuotation
}

type RenderedPush struct {
	Subject  string `json:"subject"`
	HTML     string `json:"html,omitempty"`
	Markdown string `json:"markdown,omitempty"`
	Text     string `json:"text,omitempty"`
}

type PushUserContext struct {
	ID       uint   `json:"id,omitempty"`
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty"`
}

type PushPayload struct {
	Title      string                 `json:"title"`
	Recipient  string                 `json:"recipient"`
	ThemeID    string                 `json:"theme_id,omitempty"`
	Articles   []mailer.DigestArticle `json:"articles"`
	Rendered   *RenderedPush          `json:"rendered,omitempty"`
	UserConfig map[string]any         `json:"user_config,omitempty"`
	User       *PushUserContext       `json:"user,omitempty"`
}

type TestResult struct {
	Success    bool   `json:"success"`
	MessageKey string `json:"message_key,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

type ConfigAccessor interface {
	GetString(key string) string
	GetInt(key string, fallback int) int
	GetBool(key string) bool
	GetStringSlice(key string) []string
	GetOptionConfigs(key string) map[string]map[string]any
	RawMap() map[string]any
	GetSystemConfig(key string) string
}

type TaxonomyTagSpec struct {
	Name         string              `json:"name"`
	NameI18n     map[string]string   `json:"name_i18n,omitempty"`
	Description  string              `json:"description,omitempty"`
	DescI18n     map[string]string   `json:"description_i18n,omitempty"`
	Priority     int                 `json:"priority,omitempty"`
	Keywords     []string            `json:"keywords,omitempty"`
	KeywordsI18n map[string][]string `json:"keywords_i18n,omitempty"`
}

type TaxonomyGroupSpec struct {
	Name          string            `json:"name"`
	NameI18n      map[string]string `json:"name_i18n,omitempty"`
	Description   string            `json:"description,omitempty"`
	DescI18n      map[string]string `json:"description_i18n,omitempty"`
	SelectionMode string            `json:"selection_mode"`
	MaxResults    int               `json:"max_results"`
	Tags          []TaxonomyTagSpec `json:"tags"`
}

type TaxonomySpec struct {
	Name        string              `json:"name"`
	NameI18n    map[string]string   `json:"name_i18n,omitempty"`
	Description string              `json:"description,omitempty"`
	DescI18n    map[string]string   `json:"description_i18n,omitempty"`
	Groups      []TaxonomyGroupSpec `json:"groups"`
}

type TaxonomyProvider interface {
	DefaultTaxonomy() *TaxonomySpec
}

type ActionResult struct {
	Data    map[string]any `json:"data,omitempty"`
	Message string         `json:"message,omitempty"`
}

type ActionProvider interface {
	ModuleActions() []ModuleActionSpec
}

type ActionExecutor interface {
	ExecuteAction(ctx context.Context, actionKey string, cfg ConfigAccessor, payload map[string]any) (*ActionResult, error)
}

// UserConfigProvider is optionally implemented by modules (especially push channels)
// that declare per-user / per-subscription configuration fields decoupled from core UI.
type UserConfigProvider interface {
	UserConfigSchema() []ConfigFieldSpec
}

type Module interface {
	Meta() Metadata
	ConfigSchema() []ConfigFieldSpec
	Tasks() []TaskSpec
	Locales() map[string]map[string]string
}

type ScraperModule interface {
	Module
	Scrape(ctx context.Context, taskKey string, cfg ConfigAccessor) ([]ScrapedItem, error)
	TestConfig(ctx context.Context, cfg ConfigAccessor) TestResult
}

type PushModule interface {
	Module
	Push(ctx context.Context, taskKey string, cfg ConfigAccessor, payload PushPayload) error
	TestConfig(ctx context.Context, cfg ConfigAccessor) TestResult
}
