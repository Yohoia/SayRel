package providers

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// presets.json is copied from SayRel/src/shared/providerPresets.ts. No
// endpoint, model ID, ordering or default is inferred from a vendor name.
//
//go:embed presets.json
var presetJSON []byte

type Preset struct {
	ID, Name                            string
	Service                             Service
	Protocol, Endpoint                  string
	Models                              []string
	Logo, HelpURL, DocsURL, Description string
}

var Presets = func() []Preset {
	var out []Preset
	if err := json.Unmarshal(presetJSON, &out); err != nil {
		panic(err)
	}
	return out
}()

func (p Preset) Profile() Profile {
	profile := Profile{ID: p.ID, PresetID: p.ID, Name: p.Name, Service: p.Service, Protocol: p.Protocol, Endpoint: p.Endpoint, Models: slices.Clone(p.Models), ResourceID: "volc.bigasr.sauc.duration", APIVersion: "2024-10-21"}
	if p.Service == ServiceRefinement {
		profile.ThinkingMode = "auto"
	}
	return profile
}

// CatalogProfiles supplies all presets while preserving saved profiles and
// credentials. Unconfigured catalog entries stay disabled until saved.
func CatalogProfiles(state ServiceProviders) []Profile {
	out := make([]Profile, 0, len(Presets)+len(state.Profiles))
	seen := map[string]bool{}
	for _, preset := range Presets {
		profile := preset.Profile()
		for _, saved := range state.Profiles {
			if saved.ID == preset.ID {
				profile = saved
				break
			}
		}
		out = append(out, profile)
		seen[profile.ID] = true
	}
	for _, profile := range state.Profiles {
		if !seen[profile.ID] {
			out = append(out, profile)
		}
	}
	return out
}
