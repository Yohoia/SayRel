package app

import (
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

func TestDictionaryModelRequiresOptInAndTracksProviderChanges(t *testing.T) {
	s := settings.Defaults()
	if dictionaryModelConfig(s).Enabled {
		t.Fatal("local learning implicitly enabled model use")
	}
	s.DictionaryModelLearning = true
	if !dictionaryModelConfig(s).Enabled || dictionaryModelConfig(s).Analyze != nil {
		t.Fatal("missing provider silently became a fallback")
	}
	s.ServiceProviders = providers.ServiceProviders{Profiles: []providers.Profile{{ID: "writer", Service: providers.ServiceRefinement, Enabled: true, Protocol: "openai-chat", Endpoint: "https://model.example/v1", Models: []string{"model"}, APIKey: "synthetic-first"}}, Refinement: &providers.Selection{ProviderID: "writer", Model: "model"}}
	first := dictionaryModelConfig(s)
	if first.Analyze == nil {
		t.Fatal("selected writing model not reused")
	}
	s.ServiceProviders.Profiles[0].APIKey = "synthetic-second"
	if dictionaryModelConfig(s).Key == first.Key {
		t.Fatal("credential change kept stale analysis valid")
	}
	s.DictionaryModelLearning = false
	if dictionaryModelConfig(s).Enabled {
		t.Fatal("model mode ignored its only learning switch")
	}
}
