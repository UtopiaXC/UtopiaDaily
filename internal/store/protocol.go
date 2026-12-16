package store

import (
	"strconv"
	"strings"
)

const (
	KindScraper        = "scraper"
	KindPush           = "push"
	KindNewspaperTheme = "newspaper_theme"
	KindPushTheme      = "push_theme"

	OfficialStoreName     = "UtopiaDaily Official Store"
	OfficialStoreRepoURL  = "https://github.com/UtopiaXC/UtopiaDaily"
	OfficialStoreRawBase  = "https://raw.githubusercontent.com/UtopiaXC/UtopiaDaily/main/store/"
	OfficialStoreIndexURL = OfficialStoreRawBase + "store.json"
)

type StoreRepoMeta struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	Maintainer  string `json:"maintainer,omitempty"`
}

type StoreItem struct {
	ID             string            `json:"id"`
	Kind           string            `json:"kind"`
	Name           string            `json:"name"`
	NameI18n       map[string]string `json:"name_i18n,omitempty"`
	Description    string            `json:"description,omitempty"`
	DescI18n       map[string]string `json:"description_i18n,omitempty"`
	Version        string            `json:"version"`
	MinCoreVersion string            `json:"min_core_version,omitempty"`
	Author         string            `json:"author"`
	Runtime        string            `json:"runtime,omitempty"`
	HasTaxonomy    bool              `json:"has_taxonomy,omitempty"`
	Tags           []string          `json:"tags,omitempty"`
	DownloadURL    string            `json:"download_url"`
	SHA256         string            `json:"sha256,omitempty"`
	Homepage       string            `json:"homepage,omitempty"`
	PreviewURL     string            `json:"preview_url,omitempty"`
}

type StoreIndex struct {
	SchemaVersion int           `json:"schema_version"`
	GeneratedAt   string        `json:"generated_at,omitempty"`
	Repository    StoreRepoMeta `json:"repository"`
	Items         []StoreItem   `json:"items"`
}

func IsValidKind(kind string) bool {
	switch kind {
	case KindScraper, KindPush, KindNewspaperTheme, KindPushTheme:
		return true
	default:
		return false
	}
}

// CompareVersion returns 1 if a > b, -1 if a < b, 0 if equal (comparing dot-separated numeric prefixes).
func CompareVersion(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va := 0
		if i < len(pa) {
			va = pa[i]
		}
		vb := 0
		if i < len(pb) {
			vb = pb[i]
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}

func parseSemverParts(v string) []int {
	v = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V"))
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	if v == "" {
		return []int{0}
	}
	segs := strings.Split(v, ".")
	out := make([]int, 0, len(segs))
	for _, s := range segs {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			n = 0
		}
		out = append(out, n)
	}
	return out
}
