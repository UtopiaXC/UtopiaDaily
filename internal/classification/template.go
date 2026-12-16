package classification

import (
	"encoding/json"
	"io/fs"
	"strings"

	basei18n "github.com/UtopiaXC/UtopiaDaily/internal/i18n"
)

// DefaultTemplate loads the 3-tier default news taxonomy for the requested locale
// directly from the embedded i18n locale assets (taxonomy_<locale>.json).
func DefaultTemplate(locale string) ProfileSpec {
	locFS, err := basei18n.BaseLocalesFS()
	if err != nil {
		return ProfileSpec{}
	}

	norm := strings.ReplaceAll(strings.TrimSpace(locale), "-", "_")
	candidates := buildTaxonomyLocaleCandidates(locFS, norm)
	for _, filename := range candidates {
		raw, readErr := fs.ReadFile(locFS, filename)
		if readErr != nil {
			continue
		}
		var spec ProfileSpec
		if jsonErr := json.Unmarshal(raw, &spec); jsonErr == nil && len(spec.Groups) > 0 {
			return spec
		}
	}
	return ProfileSpec{}
}

func buildTaxonomyLocaleCandidates(locFS fs.FS, locale string) []string {
	var out []string
	seen := make(map[string]bool)
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}

	if locale != "" {
		add("taxonomy_" + locale + ".json")
		langPrefix := strings.ToLower(strings.SplitN(locale, "_", 2)[0])
		if entries, err := fs.ReadDir(locFS, "."); err == nil {
			for _, e := range entries {
				fn := e.Name()
				if e.IsDir() || !strings.HasPrefix(fn, "taxonomy_") || !strings.HasSuffix(fn, ".json") {
					continue
				}
				code := strings.TrimSuffix(strings.TrimPrefix(fn, "taxonomy_"), ".json")
				cPrefix := strings.ToLower(strings.SplitN(code, "_", 2)[0])
				if cPrefix == langPrefix {
					add(fn)
				}
			}
		}
	}
	add("taxonomy_en_US.json")
	add("taxonomy_zh_CN.json")
	return out
}
