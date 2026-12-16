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
		r.i18nManager.ResetThemes()
		for _, d := range next {
			if len(d.Locales) > 0 {
				r.i18nManager.RegisterThemeLocales("theme_"+d.ID, d.Locales)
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
				"zh_TW": {
					"theme.classic.description":                     "經典報紙雙欄與襯線排版風格",
					"theme.classic.config.accent_color.desc":        "強調與選取框顏色",
					"theme.classic.config.controls_bg.desc":         "頂部控制項背景色",
					"theme.classic.config.controls_text.desc":       "頂部控制項文字色",
					"theme.classic.config.show_dashboard_link.desc": "顯示控制台按鈕",
				},
				"ja_JP": {
					"theme.classic.description":                     "クラシックな新聞紙風のセリフ体レイアウト",
					"theme.classic.config.accent_color.desc":        "アクセント色",
					"theme.classic.config.controls_bg.desc":         "上部コントロール背景色",
					"theme.classic.config.controls_text.desc":       "上部コントロール文字色",
					"theme.classic.config.show_dashboard_link.desc": "管理画面リンクを表示",
				},
				"ko_KR": {
					"theme.classic.description":                     "클래식 신문 지면 스타일의 세리프 레이아웃",
					"theme.classic.config.accent_color.desc":        "강조 및 활성 색상",
					"theme.classic.config.controls_bg.desc":         "상단 컨트롤 배경색",
					"theme.classic.config.controls_text.desc":       "상단 컨트롤 텍스트 색상",
					"theme.classic.config.show_dashboard_link.desc": "관리자 콘솔 링크 표시",
				},
				"fr_FR": {
					"theme.classic.description":                     "Mise en page éditoriale classique avec empattements",
					"theme.classic.config.accent_color.desc":        "Couleur d'accentuation",
					"theme.classic.config.controls_bg.desc":         "Fond des contrôles supérieurs",
					"theme.classic.config.controls_text.desc":       "Couleur du texte supérieur",
					"theme.classic.config.show_dashboard_link.desc": "Afficher le lien tableau de bord",
				},
				"de_DE": {
					"theme.classic.description":                     "Klassisches Zeitungs-Layout mit Serifenschrift",
					"theme.classic.config.accent_color.desc":        "Akzent- und Aktivfarbe",
					"theme.classic.config.controls_bg.desc":         "Hintergrund der Kopfleiste",
					"theme.classic.config.controls_text.desc":       "Textfarbe der Kopfleiste",
					"theme.classic.config.show_dashboard_link.desc": "Link zum Dashboard anzeigen",
				},
				"ru_RU": {
					"theme.classic.description":                     "Классическая газетная вёрстка с антиквенным шрифтом",
					"theme.classic.config.accent_color.desc":        "Акцентный цвет",
					"theme.classic.config.controls_bg.desc":         "Фон верхней панели",
					"theme.classic.config.controls_text.desc":       "Цвет текста верхней панели",
					"theme.classic.config.show_dashboard_link.desc": "Показывать ссылку на панель",
				},
				"it_IT": {
					"theme.classic.description":                     "Impaginazione editoriale classica stile quotidiano con grazie",
					"theme.classic.config.accent_color.desc":        "Colore principale",
					"theme.classic.config.controls_bg.desc":         "Sfondo controlli superiori",
					"theme.classic.config.controls_text.desc":       "Colore testo controlli superiori",
					"theme.classic.config.show_dashboard_link.desc": "Mostra collegamento dashboard",
				},
				"es_ES": {
					"theme.classic.description":                     "Diseño editorial clásico de periódico con tipografía serif",
					"theme.classic.config.accent_color.desc":        "Color de acento",
					"theme.classic.config.controls_bg.desc":         "Fondo de controles superiores",
					"theme.classic.config.controls_text.desc":       "Color de texto superior",
					"theme.classic.config.show_dashboard_link.desc": "Mostrar enlace al panel",
				},
				"pt_PT": {
					"theme.classic.description":                     "Esquema editorial clássico de jornal com tipografia serifada",
					"theme.classic.config.accent_color.desc":        "Cor de destaque",
					"theme.classic.config.controls_bg.desc":         "Cor de fundo dos controlos",
					"theme.classic.config.controls_text.desc":       "Cor de texto dos controlos",
					"theme.classic.config.show_dashboard_link.desc": "Mostrar ligação ao painel",
				},
				"pt_BR": {
					"theme.classic.description":                     "Layout editorial clássico de jornal com fonte serifada",
					"theme.classic.config.accent_color.desc":        "Cor de destaque",
					"theme.classic.config.controls_bg.desc":         "Fundo dos controles superiores",
					"theme.classic.config.controls_text.desc":       "Cor do texto superior",
					"theme.classic.config.show_dashboard_link.desc": "Exibir link do painel",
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
				"zh_TW": {
					"theme.push_classic.name":                     "經典報刊摘要",
					"theme.push_classic.description":              "傳統報頭與雙線分隔的暖色閱讀版式",
					"theme.push_classic.config.accent_color.desc": "標題強調色",
					"theme.push_classic.config.show_summary.desc": "顯示文章摘要",
					"theme.push_classic.config.footer_note.desc":  "頁尾附註",
				},
				"ja_JP": {
					"theme.push_classic.name":                     "クラシック新聞ダイジェスト",
					"theme.push_classic.description":              "落ち着いた紙面ヘッダーと罫線を用いた配信レイアウト",
					"theme.push_classic.config.accent_color.desc": "強調リンク色",
					"theme.push_classic.config.show_summary.desc": "記事要約を表示",
					"theme.push_classic.config.footer_note.desc":  "フッター注記",
				},
				"ko_KR": {
					"theme.push_classic.name":                     "클래식 신문 다이제스트",
					"theme.push_classic.description":              "전통 제호와 구분선을 활용한 따뜻한 이메일 판형",
					"theme.push_classic.config.accent_color.desc": "링크 강조 색상",
					"theme.push_classic.config.show_summary.desc": "기사 요약 표시",
					"theme.push_classic.config.footer_note.desc":  "바닥글 메모",
				},
				"fr_FR": {
					"theme.push_classic.name":                     "Synthèse éditoriale classique",
					"theme.push_classic.description":              "Mise en page chaleureuse façon journal avec bandeau supérieur",
					"theme.push_classic.config.accent_color.desc": "Couleur des liens",
					"theme.push_classic.config.show_summary.desc": "Afficher le résumé",
					"theme.push_classic.config.footer_note.desc":  "Note de pied de page",
				},
				"de_DE": {
					"theme.push_classic.name":                     "Klassisches Zeitungs-Digest",
					"theme.push_classic.description":              "Warmes Zeitungskopf-Layout mit Doppellinien für den Versand",
					"theme.push_classic.config.accent_color.desc": "Link-Akzentfarbe",
					"theme.push_classic.config.show_summary.desc": "Artikelzusammenfassung anzeigen",
					"theme.push_classic.config.footer_note.desc":  "Fußzeilenhinweis",
				},
				"ru_RU": {
					"theme.push_classic.name":                     "Классический газетный дайджест",
					"theme.push_classic.description":              "Традиционная шапка и разделительные линии в тёплой палитре",
					"theme.push_classic.config.accent_color.desc": "Акцентный цвет ссылок",
					"theme.push_classic.config.show_summary.desc": "Показывать краткую сводку",
					"theme.push_classic.config.footer_note.desc":  "Примечание в подвале",
				},
				"it_IT": {
					"theme.push_classic.name":                     "Rassegna Editoriale Classica",
					"theme.push_classic.description":              "Impaginazione calda in stile testata di giornale",
					"theme.push_classic.config.accent_color.desc": "Colore link",
					"theme.push_classic.config.show_summary.desc": "Mostra riassunto articolo",
					"theme.push_classic.config.footer_note.desc":  "Nota a piè di pagina",
				},
				"es_ES": {
					"theme.push_classic.name":                     "Boletín Editorial Clásico",
					"theme.push_classic.description":              "Diseño cálido de cabecera periodística con líneas dobles",
					"theme.push_classic.config.accent_color.desc": "Color de enlace",
					"theme.push_classic.config.show_summary.desc": "Mostrar resumen del artículo",
					"theme.push_classic.config.footer_note.desc":  "Nota al pie",
				},
				"pt_PT": {
					"theme.push_classic.name":                     "Resumo Editorial Clássico",
					"theme.push_classic.description":              "Esquema clássico de cabeçalho jornalístico para correio eletrónico",
					"theme.push_classic.config.accent_color.desc": "Cor das ligações",
					"theme.push_classic.config.show_summary.desc": "Mostrar resumo do artigo",
					"theme.push_classic.config.footer_note.desc":  "Nota de rodapé",
				},
				"pt_BR": {
					"theme.push_classic.name":                     "Resumo Editorial Clássico",
					"theme.push_classic.description":              "Layout aconchegante com cabeçalho jornalístico para e-mail",
					"theme.push_classic.config.accent_color.desc": "Cor de destaque dos links",
					"theme.push_classic.config.show_summary.desc": "Exibir resumo do artigo",
					"theme.push_classic.config.footer_note.desc":  "Nota de rodapé",
				},
			},
		},
	}
}
