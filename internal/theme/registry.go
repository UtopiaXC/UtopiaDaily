package theme

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	pkgi18n "github.com/UtopiaXC/UtopiaDaily/internal/pkg/i18n"
)

type Registry struct {
	mu          sync.RWMutex
	themesDir   string
	themes      map[string]Descriptor
	i18nManager *pkgi18n.Assembler
}

func NewRegistry(themesDir string, i18nMgr *pkgi18n.Assembler) *Registry {
	if strings.TrimSpace(themesDir) == "" {
		themesDir = "themes"
	}
	return &Registry{
		themesDir:   themesDir,
		themes:      make(map[string]Descriptor),
		i18nManager: i18nMgr,
	}
}

func (r *Registry) ThemesDir() string {
	return r.themesDir
}

func (r *Registry) ReloadAll() error {
	next := make(map[string]Descriptor)
	for _, d := range builtinNewspaperThemes() {
		next[d.ID] = d
	}
	for _, d := range builtinPushThemes() {
		next[d.ID] = d
	}

	r.scanDir(next, filepath.Join(r.themesDir, "newspaper"), model.ThemeKindNewspaper)
	r.scanDir(next, filepath.Join(r.themesDir, "push"), model.ThemeKindPush)

	r.mu.Lock()
	r.themes = next
	r.mu.Unlock()

	if r.i18nManager != nil {
		for _, d := range next {
			if len(d.Locales) > 0 {
				r.i18nManager.RegisterModuleLocales("theme_"+d.ID, d.Locales)
			}
		}
		r.i18nManager.Rebuild()
	}
	return nil
}

func (r *Registry) scanDir(dest map[string]Descriptor, baseDir, expectedKind string) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(baseDir, entry.Name())
		m, locs, err := LoadThemeDir(dir)
		if err != nil {
			continue
		}
		mappedKind := model.ThemeKindNewspaper
		if m.Kind == ManifestKindPush {
			mappedKind = model.ThemeKindPush
		}
		if mappedKind != expectedKind {
			continue
		}
		// Never allow external themes to shadow built-in IDs
		if existing, exists := dest[m.ID]; exists && existing.Source == model.ThemeSourceBuiltin {
			continue
		}

		nameKey := "theme." + m.ID + ".name"
		descKey := "theme." + m.ID + ".description"
		if len(locs) == 0 && (m.Name != "" || m.Description != "") {
			locs = map[string]map[string]string{
				"en_US": {
					nameKey: m.Name,
					descKey: m.Description,
				},
				"zh_CN": {
					nameKey: m.Name,
					descKey: m.Description,
				},
			}
		}

		dest[m.ID] = Descriptor{
			ID:                 m.ID,
			Kind:               mappedKind,
			Source:             model.ThemeSourceExternal,
			NameKey:            nameKey,
			DescriptionKey:     descKey,
			Version:            m.Version,
			Author:             m.Author,
			Entry:              m.Entry,
			PreviewPath:        m.Preview,
			Dir:                dir,
			Formats:            m.Formats,
			CompatibleChannels: m.CompatibleChannels,
			OwnsControls:       m.OwnsControls,
			Configs:            m.Configs,
			Locales:            locs,
		}
	}
}

func (r *Registry) Get(id string) (Descriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.themes[id]
	return d, ok
}

func (r *Registry) List(kind string) []Descriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Descriptor, 0, len(r.themes))
	for _, d := range r.themes {
		if kind == "" || d.Kind == kind {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source == model.ThemeSourceBuiltin
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func builtinNewspaperThemes() []Descriptor {
	v := module.DefaultVersion
	return []Descriptor{
		{
			ID:             "classic",
			Kind:           model.ThemeKindNewspaper,
			Source:         model.ThemeSourceBuiltin,
			NameKey:        "newspaper.theme.classic",
			DescriptionKey: "theme.classic.description",
			Version:        v,
			Author:         "UtopiaXC",
			OwnsControls:   true,
			Configs: []module.ConfigFieldSpec{
				{Key: "accent_color", Type: "string", DefaultValue: "#111827", SortOrder: 1},
				{Key: "controls_bg", Type: "string", DefaultValue: "#ffffff", SortOrder: 2},
				{Key: "controls_text", Type: "string", DefaultValue: "#111827", SortOrder: 3},
				{Key: "show_dashboard_link", Type: "bool", DefaultValue: "true", SortOrder: 4},
			},
			Locales: map[string]map[string]string{
				"zh_CN": {
					"theme.classic.description":                     "经典纸媒双栏与衬线排版风格",
					"theme.classic.config.accent_color.desc":        "强调与选中边框色",
					"theme.classic.config.controls_bg.desc":         "顶部控件背景色",
					"theme.classic.config.controls_text.desc":       "顶部控件文字色",
					"theme.classic.config.show_dashboard_link.desc": "显示控制台跳转按钮",
				},
				"en_US": {
					"theme.classic.description":                     "Classic editorial serif broadsheet layout",
					"theme.classic.config.accent_color.desc":        "Accent & Active Color",
					"theme.classic.config.controls_bg.desc":         "Top Controls Background",
					"theme.classic.config.controls_text.desc":       "Top Controls Text Color",
					"theme.classic.config.show_dashboard_link.desc": "Show Dashboard Link",
				},
			},
		},
		{
			ID:             "modern",
			Kind:           model.ThemeKindNewspaper,
			Source:         model.ThemeSourceBuiltin,
			NameKey:        "newspaper.theme.modern",
			DescriptionKey: "theme.modern.description",
			Version:        v,
			Author:         "UtopiaXC",
			OwnsControls:   true,
			Configs: []module.ConfigFieldSpec{
				{Key: "accent_color", Type: "string", DefaultValue: "#2563eb", SortOrder: 1},
				{Key: "controls_bg", Type: "string", DefaultValue: "#f8fafc", SortOrder: 2},
				{Key: "controls_text", Type: "string", DefaultValue: "#0f172a", SortOrder: 3},
				{Key: "show_dashboard_link", Type: "bool", DefaultValue: "true", SortOrder: 4},
			},
			Locales: map[string]map[string]string{
				"zh_CN": {
					"theme.modern.description":                     "现代极简网格卡片风格",
					"theme.modern.config.accent_color.desc":        "主题强调色",
					"theme.modern.config.controls_bg.desc":         "顶部控件背景色",
					"theme.modern.config.controls_text.desc":       "顶部控件文字色",
					"theme.modern.config.show_dashboard_link.desc": "显示控制台跳转按钮",
				},
				"en_US": {
					"theme.modern.description":                     "Clean modern card grid layout",
					"theme.modern.config.accent_color.desc":        "Accent Color",
					"theme.modern.config.controls_bg.desc":         "Top Controls Background",
					"theme.modern.config.controls_text.desc":       "Top Controls Text Color",
					"theme.modern.config.show_dashboard_link.desc": "Show Dashboard Link",
				},
			},
		},
		{
			ID:             "feed",
			Kind:           model.ThemeKindNewspaper,
			Source:         model.ThemeSourceBuiltin,
			NameKey:        "newspaper.theme.feed",
			DescriptionKey: "theme.feed.description",
			Version:        v,
			Author:         "UtopiaXC",
			OwnsControls:   true,
			Configs: []module.ConfigFieldSpec{
				{Key: "accent_color", Type: "string", DefaultValue: "#0f172a", SortOrder: 1},
				{Key: "controls_bg", Type: "string", DefaultValue: "#ffffff", SortOrder: 2},
				{Key: "controls_text", Type: "string", DefaultValue: "#0f172a", SortOrder: 3},
				{Key: "show_dashboard_link", Type: "bool", DefaultValue: "true", SortOrder: 4},
			},
			Locales: map[string]map[string]string{
				"zh_CN": {
					"theme.feed.description":                     "紧凑高效的时间线信息流布局",
					"theme.feed.config.accent_color.desc":        "激活状态强调色",
					"theme.feed.config.controls_bg.desc":         "顶部控件背景色",
					"theme.feed.config.controls_text.desc":       "顶部控件文字色",
					"theme.feed.config.show_dashboard_link.desc": "显示控制台跳转按钮",
				},
				"en_US": {
					"theme.feed.description":                     "Compact chronological timeline feed layout",
					"theme.feed.config.accent_color.desc":        "Active Accent Color",
					"theme.feed.config.controls_bg.desc":         "Top Controls Background",
					"theme.feed.config.controls_text.desc":       "Top Controls Text Color",
					"theme.feed.config.show_dashboard_link.desc": "Show Dashboard Link",
				},
			},
		},
	}
}

func builtinPushThemes() []Descriptor {
	v := module.DefaultVersion
	return []Descriptor{
		{
			ID:             "push_classic",
			Kind:           model.ThemeKindPush,
			Source:         model.ThemeSourceBuiltin,
			NameKey:        "theme.push_classic.name",
			DescriptionKey: "theme.push_classic.description",
			Version:        v,
			Author:         "UtopiaXC",
			Formats:        []string{"html", "markdown", "text"},
			Configs: []module.ConfigFieldSpec{
				{Key: "accent_color", Type: "string", DefaultValue: "#1d4ed8", SortOrder: 1},
				{Key: "show_summary", Type: "bool", DefaultValue: "true", SortOrder: 2},
				{Key: "footer_note", Type: "string", DefaultValue: "Automated News Digest", SortOrder: 3},
			},
			Locales: map[string]map[string]string{
				"zh_CN": {
					"theme.push_classic.name":                     "经典报刊摘要",
					"theme.push_classic.description":              "传统报头与双线分隔的暖色阅读版式",
					"theme.push_classic.config.accent_color.desc": "标题强调色",
					"theme.push_classic.config.show_summary.desc": "展示文章摘要",
					"theme.push_classic.config.footer_note.desc":  "页脚附注",
				},
				"en_US": {
					"theme.push_classic.name":                     "Classic Editorial Digest",
					"theme.push_classic.description":              "Warm broadsheet masthead email and digest layout",
					"theme.push_classic.config.accent_color.desc": "Link Accent Color",
					"theme.push_classic.config.show_summary.desc": "Show Article Summary",
					"theme.push_classic.config.footer_note.desc":  "Footer Note",
				},
			},
		},
		{
			ID:             "push_modern",
			Kind:           model.ThemeKindPush,
			Source:         model.ThemeSourceBuiltin,
			NameKey:        "theme.push_modern.name",
			DescriptionKey: "theme.push_modern.description",
			Version:        v,
			Author:         "UtopiaXC",
			Formats:        []string{"html", "markdown", "text"},
			Configs: []module.ConfigFieldSpec{
				{Key: "header_bg", Type: "string", DefaultValue: "#0f172a", SortOrder: 1},
				{Key: "accent_color", Type: "string", DefaultValue: "#2563eb", SortOrder: 2},
				{Key: "show_summary", Type: "bool", DefaultValue: "true", SortOrder: 3},
			},
			Locales: map[string]map[string]string{
				"zh_CN": {
					"theme.push_modern.name":                     "现代卡片简报",
					"theme.push_modern.description":              "深色顶栏搭配轻量卡片的现代推送风格",
					"theme.push_modern.config.header_bg.desc":    "顶栏背景色",
					"theme.push_modern.config.accent_color.desc": "链接强调色",
					"theme.push_modern.config.show_summary.desc": "展示文章摘要",
				},
				"en_US": {
					"theme.push_modern.name":                     "Modern Card Brief",
					"theme.push_modern.description":              "Crisp slate header with card-styled digest blocks",
					"theme.push_modern.config.header_bg.desc":    "Header Background Color",
					"theme.push_modern.config.accent_color.desc": "Link Accent Color",
					"theme.push_modern.config.show_summary.desc": "Show Article Summary",
				},
			},
		},
	}
}
