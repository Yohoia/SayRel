package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

func dictionaryModelConfig(s settings.Settings) learning.ModelConfig {
	config := learning.ModelConfig{Enabled: s.DictionaryModelLearning}
	if !config.Enabled {
		return config
	}
	p, model, ok, err := providers.SelectedProvider(s.ServiceProviders, providers.ServiceRefinement)
	// Include credentials in an in-memory hash so credential changes invalidate
	// results, but never log or persist the profile or fingerprint.
	raw, _ := json.Marshal(struct {
		Profile providers.Profile
		Model   string
	}{p, model})
	config.Key = fmt.Sprintf("%x", sha256.Sum256(raw))
	if err == nil && ok {
		config.Analyze = func(ctx context.Context, before, after string) ([]string, error) {
			return providers.LearnHotwords(ctx, p, model, before, after)
		}
	}
	return config
}
