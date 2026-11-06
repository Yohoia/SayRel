package hub

import (
	"errors"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

// A user's explicit global Enable action activates the existing default,
// or the only usable configured provider. Never guess between alternatives.
func enableConfiguredSearch(config websearch.Config) (websearch.Config, error) {
	next := config.Clone()
	selected := next.Profile(next.Provider)
	if _, err := websearch.Validate(selected, true); err != nil || selected.CredentialsUnavailable {
		enabled, configured := []websearch.Profile{}, []websearch.Profile{}
		for _, id := range websearch.IDs {
			p := next.Profile(id)
			if _, err := websearch.Validate(p, true); err != nil || p.CredentialsUnavailable {
				continue
			}
			configured = append(configured, p)
			if p.Enabled {
				enabled = append(enabled, p)
			}
		}
		candidates := enabled
		if len(candidates) == 0 {
			candidates = configured
		}
		if len(candidates) == 0 {
			return config, errors.New("请先配置检索服务商的 API Key。")
		}
		if len(candidates) != 1 {
			return config, errors.New("有多个可用检索服务，请先选择默认服务。")
		}
		selected = candidates[0]
	}
	selected.Enabled = true
	next.Put(selected)
	next.Provider = selected.Provider
	next.Enabled = true
	return next, nil
}
