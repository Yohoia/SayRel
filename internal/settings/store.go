package settings

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// KeychainService is the generic-password service name under which provider
// credentials are stored in the macOS keychain.
const KeychainService = "com.sayrel.app.credentials"

// CredentialStore abstracts the macOS keychain so this package stays free of
// the native layer. The concrete implementation lives in main and wraps the
// KeychainHelper dylib.
type CredentialStore interface {
	Get(account string) (string, error)
	Set(account string, value string) error
	Delete(account string) error
}

// persisted mirrors the electron-store document used by the original
// src/main/lib/settings.ts: a JSON object whose "settings" key holds the
// sanitized settings. Provider credentials are not stored here; they belong
// in the macOS keychain and are wired in a later M4 step.
type persisted struct {
	Settings Settings `json:"settings"`
	DeviceID string   `json:"deviceId,omitempty"`
}

// Store loads and saves the full settings document as JSON, matching the
// electron-store semantics of the original settings module without the
// keychain-encrypted credential envelopes yet.
type Store struct {
	path        string
	creds       CredentialStore
	mu          sync.Mutex
	cache       *Settings
	deviceID    string
	unavailable map[string]bool
}

// NewStore returns a Store backed by path. The parent directory is created
// on first save; reading a missing file returns defaults.
func NewStore(path string) *Store {
	return newStore(path, nil)
}

// NewStoreWithCredentials returns a Store that hydrates and persists provider
// credentials through creds (the macOS keychain) instead of the JSON document.
func NewStoreWithCredentials(path string, creds CredentialStore) *Store {
	return newStore(path, creds)
}

func newStore(path string, creds CredentialStore) *Store {
	return &Store{path: path, creds: creds}
}

// Get returns the merged runtime settings, loading and caching the document
// on first access. The returned value is a deep copy and safe to mutate.
func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cache != nil {
		return s.cache.Clone()
	}

	doc := persisted{}
	loaded := false
	if data, err := os.ReadFile(s.path); err == nil && len(data) > 0 {
		if json.Unmarshal(data, &doc) == nil {
			loaded = true
		}
	}
	s.deviceID = doc.DeviceID

	merged := Defaults()
	if loaded {
		merged = MergeSettings(&doc.Settings)
	}
	s.hydrateCredentials(&merged)
	s.cache = &merged
	return merged.Clone()
}

// Save persists a runtime settings value. Provider API keys and access
// tokens are stripped before writing, matching the original sanitized
// persist path; callers are responsible for keeping credentials in the
// keychain layer.
func (s *Store) Save(next Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	merged := MergeSettings(&next)
	if err := s.persistCredentials(merged); err != nil {
		return err
	}
	if s.deviceID == "" {
		s.deviceID = newDeviceID()
	}
	doc := persisted{
		Settings: sanitize(merged),
		DeviceID: s.deviceID,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		return err
	}
	s.cache = &merged
	return nil
}

// Reset restores and persists the default settings.
func (s *Store) Reset() error {
	return s.Save(Defaults())
}

// DeviceID returns the stable device identifier, creating and persisting it
// on first use.
func (s *Store) DeviceID() (string, error) {
	s.mu.Lock()
	if s.deviceID != "" {
		id := s.deviceID
		s.mu.Unlock()
		return id, nil
	}
	s.deviceID = newDeviceID()
	settings := Defaults()
	if s.cache != nil {
		settings = *s.cache
	}
	s.mu.Unlock()

	if err := s.Save(settings); err != nil {
		return "", err
	}
	return s.deviceID, nil
}

// sanitize deep-copies settings and removes provider credentials so secrets
// never touch the JSON document.
func sanitize(s Settings) Settings {
	out := s.Clone()
	out.Provider.APIKey = ""
	for i := range out.ServiceProviders.Profiles {
		out.ServiceProviders.Profiles[i].APIKey = ""
		out.ServiceProviders.Profiles[i].AccessToken = ""
	}
	return out
}

type profileCredentials struct {
	APIKey      string `json:"apiKey"`
	AccessToken string `json:"accessToken"`
}

func credentialAccount(profileID string) string {
	return "profile." + profileID
}

func (s *Store) hydrateCredentials(settings *Settings) {
	if s.creds == nil {
		return
	}
	s.unavailable = map[string]bool{}
	for i := range settings.ServiceProviders.Profiles {
		profile := &settings.ServiceProviders.Profiles[i]
		raw, err := s.creds.Get(credentialAccount(profile.ID))
		if err != nil {
			s.unavailable[profile.ID] = true
			continue
		}
		if raw == "" {
			continue
		}
		var creds profileCredentials
		if json.Unmarshal([]byte(raw), &creds) == nil {
			profile.APIKey = creds.APIKey
			profile.AccessToken = creds.AccessToken
		} else {
			s.unavailable[profile.ID] = true
		}
	}
}

func (s *Store) persistCredentials(settings Settings) error {
	if s.creds == nil {
		return nil
	}
	for _, profile := range settings.ServiceProviders.Profiles {
		account := credentialAccount(profile.ID)
		if profile.APIKey == "" && profile.AccessToken == "" {
			// As in SayRel settings.ts, unrelated settings edits must not
			// destroy credentials that could not be unlocked at startup.
			if s.unavailable[profile.ID] {
				continue
			}
			if err := s.creds.Delete(account); err != nil {
				return err
			}
			continue
		}
		raw, err := json.Marshal(profileCredentials{
			APIKey:      profile.APIKey,
			AccessToken: profile.AccessToken,
		})
		if err != nil {
			return err
		}
		if err := s.creds.Set(account, string(raw)); err != nil {
			return fmt.Errorf("save provider credentials: %w", err)
		}
		delete(s.unavailable, profile.ID)
	}
	if s.cache != nil {
		for _, old := range s.cache.ServiceProviders.Profiles {
			if !slices.ContainsFunc(settings.ServiceProviders.Profiles, func(p providers.Profile) bool { return p.ID == old.ID }) {
				if err := s.creds.Delete(credentialAccount(old.ID)); err != nil {
					return fmt.Errorf("remove provider credentials: %w", err)
				}
				delete(s.unavailable, old.ID)
			}
		}
	}
	return nil
}

func (s *Store) CredentialsUnavailable() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := []string{}
	for id := range s.unavailable {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func newDeviceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
