package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
)

func TestStoreMissingFileReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	got := NewStore(path).Get()
	if !got.ShowInDock || got.Language != "en" {
		t.Fatalf("missing file settings = %+v, want defaults", got)
	}
}

func TestWebSearchCredentialsUseVaultAndSurviveLockedRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	creds := &lockedCredStore{fakeCredStore: &fakeCredStore{values: map[string]string{}}}
	store := NewStoreWithCredentials(path, creds)
	next := store.Get()
	next.WebSearch.Enabled = true
	next.WebSearch.APIKey = "search-only-secret"
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "search-only-secret") {
		t.Fatal("search secret leaked to settings JSON")
	}
	creds.locked = true
	locked := NewStoreWithCredentials(path, creds)
	next = locked.Get()
	if !next.WebSearch.CredentialsUnavailable {
		t.Fatal("locked search credential not reported")
	}
	next.Language = "zh-CN"
	if err := locked.Save(next); err != nil {
		t.Fatal(err)
	}
	creds.locked = false
	reopened := NewStoreWithCredentials(path, creds)
	next = reopened.Get()
	if next.WebSearch.APIKey != "search-only-secret" || !next.WebSearch.Enabled {
		t.Fatal("search configuration did not survive reload")
	}
	next.WebSearch.APIKey = ""
	next.WebSearch.Enabled = false
	if err := reopened.Save(next); err != nil {
		t.Fatal(err)
	}
	if creds.values["search.firecrawl"] != "" {
		t.Fatal("cleared search key retained")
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
	next.ShowLiveTranscript = false
	if err := store.Save(next); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reopened := NewStore(path).Get()
	if reopened.Language != "zh-CN" || reopened.ShowLiveTranscript {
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
	if got := store.Get(); got.Language != "en" {
		t.Fatalf("Language after reset = %q, want en", got.Language)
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
