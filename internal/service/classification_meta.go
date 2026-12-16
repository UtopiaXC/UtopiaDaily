package service

import (
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

func ResolveSourceClassificationMeta(
	modRepo *repository.ModuleRepository,
	clsRepo *repository.ClassificationRepository,
	cfgRepo *repository.ConfigRepository,
) []SourceClassificationMetaDTO {
	if clsRepo == nil || modRepo == nil {
		return nil
	}
	mods, err := modRepo.ListByKind(module.KindScraper)
	if err != nil {
		return nil
	}
	sysProvider := "none"
	if cfgRepo != nil {
		if sysMap, err := cfgRepo.GetMap(); err == nil {
			if p := strings.ToLower(strings.TrimSpace(sysMap["classification_provider"])); p != "" {
				sysProvider = p
			}
		}
	}

	profiles, _ := clsRepo.ListProfiles()
	profileByID := make(map[uint]model.TagProfile, len(profiles))
	var defaultProfile *model.TagProfile
	for i := range profiles {
		profileByID[profiles[i].ID] = profiles[i]
		if profiles[i].IsDefault && defaultProfile == nil {
			p := profiles[i]
			defaultProfile = &p
		}
	}
	if defaultProfile == nil && len(profiles) > 0 {
		p := profiles[0]
		defaultProfile = &p
	}

	out := make([]SourceClassificationMetaDTO, 0, len(mods))
	for _, m := range mods {
		effectiveProvider := sysProvider
		var effectiveProfile *model.TagProfile
		if modCfg, err := clsRepo.GetModuleConfig(m.ID); err == nil && modCfg != nil && modCfg.OverrideSystem {
			modProv := strings.ToLower(strings.TrimSpace(modCfg.Provider))
			if modProv != "" && modProv != "system" {
				effectiveProvider = modProv
			}
			if modCfg.ProfileID != nil && *modCfg.ProfileID > 0 {
				if p, ok := profileByID[*modCfg.ProfileID]; ok {
					effectiveProfile = &p
				}
			}
		}
		if effectiveProfile == nil {
			effectiveProfile = defaultProfile
		}

		meta := SourceClassificationMetaDTO{
			ModuleID:              m.ID,
			ClassificationEnabled: effectiveProvider != "none",
			Provider:              effectiveProvider,
		}
		if effectiveProfile != nil {
			meta.ProfileID = effectiveProfile.ID
			meta.ProfileName = effectiveProfile.Name
			groups := make([]SourceTagGroupDTO, 0, len(effectiveProfile.Groups))
			for _, g := range effectiveProfile.Groups {
				tags := make([]SourceTagOptionDTO, 0, len(g.Tags))
				for _, t := range g.Tags {
					kws := make([]string, 0, len(t.Keywords))
					for _, k := range t.Keywords {
						if kw := strings.TrimSpace(k.Keyword); kw != "" {
							kws = append(kws, kw)
						}
					}
					tags = append(tags, SourceTagOptionDTO{ID: t.ID, Name: t.Name, Keywords: kws})
				}
				groups = append(groups, SourceTagGroupDTO{
					ID:   g.ID,
					Name: g.Name,
					Tags: tags,
				})
			}
			meta.Groups = groups
		}
		out = append(out, meta)
	}
	return out
}
