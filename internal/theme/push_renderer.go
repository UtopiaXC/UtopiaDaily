package theme

import (
	"bytes"
	"fmt"
	htmltpl "html/template"
	"os"
	"path/filepath"
	"strings"
	texttpl "text/template"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
	builtinpush "github.com/UtopiaXC/UtopiaDaily/internal/theme/builtin_push"
)

type PushSourceGroup struct {
	Anchor   string
	Name     string
	Count    int
	Articles []mailer.DigestArticle
}

type PushRenderContext struct {
	SiteName      string
	DigestTitle   string
	Subject       string
	GeneratedDate string
	Articles      []mailer.DigestArticle
	SourceGroups  []PushSourceGroup
	Config        map[string]any
}

func buildPushSourceGroups(articles []mailer.DigestArticle) []PushSourceGroup {
	if len(articles) == 0 {
		return nil
	}
	indexByName := make(map[string]int)
	groups := make([]PushSourceGroup, 0)
	for _, art := range articles {
		name := strings.TrimSpace(art.SourceName)
		if name == "" {
			name = "Other"
		}
		idx, ok := indexByName[name]
		if !ok {
			idx = len(groups)
			indexByName[name] = idx
			groups = append(groups, PushSourceGroup{
				Anchor: fmt.Sprintf("ud-src-%d", idx),
				Name:   name,
			})
		}
		groups[idx].Articles = append(groups[idx].Articles, art)
		groups[idx].Count = len(groups[idx].Articles)
	}
	return groups
}

type PushRenderer struct {
	reg *Registry
}

func NewPushRenderer(reg *Registry) *PushRenderer {
	return &PushRenderer{reg: reg}
}

func (pr *PushRenderer) Render(themeID string, siteName, digestTitle string, articles []mailer.DigestArticle, overrides map[string]any) (*module.RenderedPush, error) {
	if siteName == "" {
		siteName = "Utopia Daily"
	}
	if digestTitle == "" {
		digestTitle = "Daily Digest"
	}
	desc, ok := pr.reg.Get(themeID)
	if !ok || desc.Kind != model.ThemeKindPush {
		desc, ok = pr.reg.Get("push_classic")
		if !ok {
			subj, htmlBody, textBody := mailer.RenderNewsDigestEmail(siteName, digestTitle, articles)
			return &module.RenderedPush{
				Subject: subj,
				HTML:    htmlBody,
				Text:    textBody,
			}, nil
		}
	}

	cfgMap := make(map[string]any)
	for _, spec := range desc.Configs {
		switch spec.Type {
		case "bool", "boolean":
			cfgMap[spec.Key] = spec.DefaultValue == "true" || spec.DefaultValue == "1"
		default:
			cfgMap[spec.Key] = spec.DefaultValue
		}
	}
	for k, v := range overrides {
		if spec, found := findConfigSpec(desc.Configs, k); found && (spec.Type == "bool" || spec.Type == "boolean") {
			str := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", v)))
			cfgMap[k] = str == "true" || str == "1"
		} else {
			cfgMap[k] = v
		}
	}

	subject := fmt.Sprintf("[%s] %s", siteName, digestTitle)
	ctx := PushRenderContext{
		SiteName:      siteName,
		DigestTitle:   digestTitle,
		Subject:       subject,
		GeneratedDate: time.Now().Format("2006-01-02"),
		Articles:      articles,
		SourceGroups:  buildPushSourceGroups(articles),
		Config:        cfgMap,
	}

	htmlStr, err := pr.renderFile(desc, "template.html", true, ctx)
	if err != nil {
		return nil, err
	}
	mdStr, _ := pr.renderFile(desc, "template.md", false, ctx)
	txtStr, _ := pr.renderFile(desc, "template.txt", false, ctx)

	return &module.RenderedPush{
		Subject:  subject,
		HTML:     htmlStr,
		Markdown: mdStr,
		Text:     txtStr,
	}, nil
}

func (pr *PushRenderer) renderFile(desc Descriptor, filename string, isHTML bool, data PushRenderContext) (string, error) {
	var raw []byte
	var err error
	if desc.Source == model.ThemeSourceBuiltin {
		raw, err = builtinpush.FS.ReadFile(desc.ID + "/" + filename)
	} else {
		raw, err = os.ReadFile(filepath.Join(desc.Dir, filename))
	}
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if isHTML {
		t, err := htmltpl.New(filename).Funcs(htmltpl.FuncMap{
			"stripMarkdown": stripMarkdownSimple,
			"truncate":      truncateStr,
			"upper":         strings.ToUpper,
			"add":           func(a, b int) int { return a + b },
			"dict":          templateDict,
		}).Parse(string(raw))
		if err != nil {
			return "", err
		}
		if err := t.Execute(&buf, data); err != nil {
			return "", err
		}
		return buf.String(), nil
	}

	t, err := texttpl.New(filename).Funcs(texttpl.FuncMap{
		"stripMarkdown": stripMarkdownSimple,
		"truncate":      truncateStr,
		"upper":         strings.ToUpper,
		"add":           func(a, b int) int { return a + b },
		"dict":          templateDict,
	}).Parse(string(raw))
	if err != nil {
		return "", err
	}
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func templateDict(values ...any) map[string]any {
	out := make(map[string]any, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		key := fmt.Sprintf("%v", values[i])
		out[key] = values[i+1]
	}
	return out
}

func findConfigSpec(specs []module.ConfigFieldSpec, key string) (module.ConfigFieldSpec, bool) {
	for _, s := range specs {
		if s.Key == key {
			return s, true
		}
	}
	return module.ConfigFieldSpec{}, false
}

func stripMarkdownSimple(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "```", "")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "~~", "")
	s = strings.ReplaceAll(s, "`", "")
	return strings.TrimSpace(s)
}

func truncateStr(s string, max int) string {
	if max <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
}
