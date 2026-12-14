package theme

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

const (
	ManifestKindNewspaper = "newspaper_theme"
	ManifestKindPush      = "push_theme"
)

type Manifest struct {
	ID                 string                   `json:"id"`
	Kind               string                   `json:"kind"`
	Name               string                   `json:"name,omitempty"`
	Description        string                   `json:"description,omitempty"`
	Version            string                   `json:"version"`
	Author             string                   `json:"author"`
	Entry              string                   `json:"entry,omitempty"`
	Preview            string                   `json:"preview,omitempty"`
	Formats            []string                 `json:"formats,omitempty"`
	CompatibleChannels []string                 `json:"compatible_channels,omitempty"`
	OwnsControls       bool                     `json:"owns_controls,omitempty"`
	Configs            []module.ConfigFieldSpec `json:"configs,omitempty"`
}

type Descriptor struct {
	ID                 string
	Kind               string // "newspaper" | "push"
	Source             string // "builtin" | "external"
	NameKey            string
	DescriptionKey     string
	Version            string
	Author             string
	Entry              string
	PreviewPath        string
	Dir                string
	Formats            []string
	CompatibleChannels []string
	OwnsControls       bool
	Configs            []module.ConfigFieldSpec
	Locales            map[string]map[string]string
}

func LoadThemeDir(dir string) (*Manifest, map[string]map[string]string, error) {
	manifestPath := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, nil, fmt.Errorf("parse theme manifest %s: %w", manifestPath, err)
	}
	m.ID = strings.TrimSpace(m.ID)
	if m.ID == "" {
		return nil, nil, errors.New("theme manifest missing id")
	}
	switch strings.ToLower(strings.TrimSpace(m.Kind)) {
	case ManifestKindNewspaper, "newspaper":
		m.Kind = ManifestKindNewspaper
	case ManifestKindPush, "push":
		m.Kind = ManifestKindPush
	default:
		return nil, nil, fmt.Errorf("invalid theme manifest kind: %s", m.Kind)
	}
	if m.Version == "" {
		m.Version = module.DefaultVersion
	}
	if m.Kind == ManifestKindNewspaper && strings.TrimSpace(m.Entry) == "" {
		m.Entry = "index.html"
	}

	locales := make(map[string]map[string]string)
	localesDir := filepath.Join(dir, "locales")
	if entries, err := os.ReadDir(localesDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			localeCode := strings.TrimSuffix(entry.Name(), ".json")
			raw, err := os.ReadFile(filepath.Join(localesDir, entry.Name()))
			if err != nil {
				continue
			}
			var dict map[string]string
			if err := json.Unmarshal(raw, &dict); err == nil {
				locales[localeCode] = dict
			}
		}
	}
	return &m, locales, nil
}
