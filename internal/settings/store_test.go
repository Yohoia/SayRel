package settings

import (
	"errors"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
)

func TestStoreMissingFileReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	got := NewStore(path).Get()
	if !got.ShowInDock || got.Language != "" {
		t.Fatalf("missing file settings = %+v, want defaults", got)
	}
}

func TestWebSearchCredentialsUseVaultAndSurviveLockedRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	creds := &lockedCredStore{fakeCredStore: &fakeCredStore{values: map[string]string{}}}
	store := NewStoreWithCredentials(path, creds)
	next := store.Get()
	next.WebSearch.Enabled = true
	next.WebSearch.Provider = "tavily"
	for _, id := range websearch.IDs {
		p := websearch.DefaultProfile(id)
		p.Enabled = true
		p.APIKey = id + "-search-only-secret"
		next.WebSearch.Put(p)
	}
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "search-only-secret") {
		t.Fatal("search secret leaked")
	}
	creds.locked = true
	locked := NewStoreWithCredentials(path, creds)
	next = locked.Get()
	for _, id := range websearch.IDs {
		if !next.WebSearch.Profile(id).CredentialsUnavailable {
			t.Fatal("locked key not reported")
		}
	}
	next.Language = "zh-CN"
	if err := locked.Save(next); err != nil {
		t.Fatal(err)
	}
	creds.locked = false
	reopened := NewStoreWithCredentials(path, creds)
	next = reopened.Get()
	for _, id := range websearch.IDs {
		if next.WebSearch.Profile(id).APIKey != id+"-search-only-secret" {
			t.Fatal("key not preserved")
		}
	}
	p := next.WebSearch.Profile("firecrawl")
	p.APIKey = ""
	p.Enabled = false
	next.WebSearch.Put(p)
	if err := reopened.Save(next); err != nil {
		t.Fatal(err)
	}
	if creds.values["search.firecrawl"] != "" || creds.values["search.tavily"] == "" {
		t.Fatal("clearing one service damaged another")
	}
}

func TestLegacySearchMigration(t *testing.T) {
	for _, provider := range []string{"firecrawl", "deepseek"} {
		t.Run(provider, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(`{"settings":{"webSearch":{"enabled":true,"provider":"`+provider+`"}}}`), 0600); err != nil {
				t.Fatal(err)
			}
			creds := &fakeCredStore{values: map[string]string{"search.firecrawl": "legacy-firecrawl-secret"}}
			got := NewStoreWithCredentials(path, creds).Get().WebSearch
			if got.Profile("firecrawl").APIKey != "legacy-firecrawl-secret" {
				t.Fatal("lost legacy credential")
			}
			if provider == "deepseek" && (got.Enabled || got.Provider != "") {
				t.Fatal("removed provider silently enabled a different service")
			}
			if provider == "firecrawl" && (!got.Enabled || !got.Profile("firecrawl").Enabled) {
				t.Fatal("legacy firecrawl configuration disabled")
			}
		})
	}
}

type lockedCredStore struct {
	*fakeCredStore
	locked bool
}

func (s *lockedCredStore) Get(account string) (string, error) {
	if s.locked {
		return "", errors.New("keychain locked")
	}
	return s.fakeCredStore.Get(account)
}

func TestRemovedProviderDeletesCredentialsAndLockedReadsSurviveEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	creds := &lockedCredStore{fakeCredStore: &fakeCredStore{values: map[string]string{}}}
	store := NewStoreWithCredentials(path, creds)
	next := Defaults()
	next.ServiceProviders.Profiles = []providers.Profile{{ID: "saved", APIKey: "secret"}}
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	creds.locked = true
	locked := NewStoreWithCredentials(path, creds)
	edited := locked.Get()
	edited.Language = "zh-CN"
	if len(locked.CredentialsUnavailable()) != 1 {
		t.Fatal("missing locked-credential state")
	}
	if err := locked.Save(edited); err != nil {
		t.Fatal(err)
	}
	if creds.values["profile.saved"] == "" {
		t.Fatal("unrelated edit erased locked credentials")
	}
	creds.locked = false
	reopened := NewStoreWithCredentials(path, creds)
	edited = reopened.Get()
	if edited.ServiceProviders.Profiles[0].APIKey != "secret" {
		t.Fatal("credential could not be recovered")
	}
	edited.ServiceProviders.Profiles = nil
	if err := reopened.Save(edited); err != nil {
		t.Fatal(err)
	}
	if creds.values["profile.saved"] != "" {
		t.Fatal("removed profile retained credentials")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStore(path)

	next := Defaults()
	next.Language = "zh-CN"
	next.LaunchAtLogin = false
	if err := store.Save(next); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reopened := NewStore(path).Get()
	if reopened.Language != "zh-CN" || reopened.LaunchAtLogin {
		t.Fatalf("reopened settings = %+v", reopened)
	}
}

func TestStoreStripsProviderCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStore(path)

	next := Defaults()
	next.ServiceProviders.Profiles = []providers.Profile{{
		ID:          "asr-aliyun_qwen",
		APIKey:      "top-secret-key",
		AccessToken: "top-secret-token",
	}}
	if err := store.Save(next); err != nil {
		t.Fatalf("Save: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(data), "top-secret-key") || strings.Contains(string(data), "top-secret-token") {
		t.Fatalf("disk document contains provider credentials:\n%s", data)
	}

	runtime := store.Get()
	if runtime.ServiceProviders.Profiles[0].APIKey != "top-secret-key" {
		t.Fatalf("in-memory settings lost runtime credential")
	}
}

func TestStoreReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStore(path)
	_ = store.Save(Defaults())

	next := Defaults()
	next.Language = "fr"
	if err := store.Save(next); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if got := store.Get(); got.Language != "" {
		t.Fatalf("Language after reset = %q, want first-launch system detection", got.Language)
	}
}

type fakeCredStore struct {
	values map[string]string
}

func (f *fakeCredStore) Get(account string) (string, error) { return f.values[account], nil }
func (f *fakeCredStore) Set(account, value string) error {
	f.values[account] = value
	return nil
}
func (f *fakeCredStore) Delete(account string) error {
	delete(f.values, account)
	return nil
}

func TestStoreHydratesAndPersistsCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	creds := &fakeCredStore{values: map[string]string{}}
	store := NewStoreWithCredentials(path, creds)

	next := Defaults()
	next.ServiceProviders.Profiles = []providers.Profile{{
		ID:          "asr-aliyun_qwen",
		APIKey:      "keychain-secret",
		AccessToken: "keychain-token",
	}}
	if err := store.Save(next); err != nil {
		t.Fatalf("Save: %v", err)
	}

	envelope := creds.values["profile.asr-aliyun_qwen"]
	if !strings.Contains(envelope, "keychain-secret") {
		t.Fatalf("credential envelope = %q", envelope)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(data), "keychain-secret") {
		t.Fatalf("disk document leaked keychain secret:\n%s", data)
	}

	reopened := NewStoreWithCredentials(path, creds).Get()
	if got := reopened.ServiceProviders.Profiles[0].APIKey; got != "keychain-secret" {
		t.Fatalf("hydrated APIKey = %q, want keychain-secret", got)
	}
}
