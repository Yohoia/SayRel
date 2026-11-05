package credentials

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

type legacyReader struct {
	values map[string]string
	err    error
	calls  int
}

func (r *legacyReader) Get(account string) (string, error) {
	r.calls++
	return r.values[account], r.err
}

func openStore(t *testing.T, dir string, legacy Reader) *Store {
	t.Helper()
	s, err := Open(dir, legacy)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestEncryptedCredentialsRoundTripAndDiskPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "credentials")
	s := openStore(t, dir, nil)
	const secret = `{"apiKey":"fixture-secret-api-key","accessToken":"fixture-secret-token"}`
	if err := s.Set("profile.one", secret); err != nil {
		t.Fatal(err)
	}
	rows, _ := s.db.Query(context.Background(), `SELECT value FROM credentials WHERE account='profile.one'`)
	first := rows.Values[0][0].([]byte)
	if err := s.Set("profile.one", secret); err != nil {
		t.Fatal(err)
	}
	rows, _ = s.db.Query(context.Background(), `SELECT value FROM credentials WHERE account='profile.one'`)
	if bytes.Equal(first, rows.Values[0][0].([]byte)) {
		t.Fatal("reused encryption nonce")
	}
	s.Close()
	s = openStore(t, dir, nil)
	if got, err := s.Get("profile.one"); err != nil || got != secret {
		t.Fatalf("reopened credential did not round trip: %v", err)
	}
	for name, mode := range map[string]os.FileMode{"": 0o700, "credentials.db": 0o600, "master.key": 0o600} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("permissions for %s: %v", name, err)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "credentials.db*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, plain := range []string{"fixture-secret-api-key", "fixture-secret-token"} {
			if bytes.Contains(data, []byte(plain)) {
				t.Fatal("plaintext secret written to database or journal")
			}
		}
	}
}

func TestCiphertextTamperingAndProviderSwapAreRejected(t *testing.T) {
	s := openStore(t, t.TempDir(), nil)
	for _, account := range []string{"profile.one", "profile.two"} {
		if err := s.Set(account, "fixture-secret"); err != nil {
			t.Fatal(err)
		}
	}
	rows, _ := s.db.Query(context.Background(), `SELECT value FROM credentials WHERE account='profile.one'`)
	data := rows.Values[0][0].([]byte)
	if _, err := s.db.Execute(context.Background(), `UPDATE credentials SET value=? WHERE account='profile.two'`, data); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("profile.two"); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("provider substitution accepted: %v", err)
	}
	data[len(data)-1] ^= 1
	s.db.Execute(context.Background(), `UPDATE credentials SET value=? WHERE account='profile.one'`, data)
	if _, err := s.Get("profile.one"); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("corrupted ciphertext accepted: %v", err)
	}
}

func TestMissingWrongAndTruncatedKeyNeverReplaceDatabase(t *testing.T) {
	for _, kind := range []string{"missing", "wrong", "truncated"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			s := openStore(t, dir, nil)
			if err := s.Set("profile.one", "fixture-secret"); err != nil {
				t.Fatal(err)
			}
			s.Close()
			dbPath, keyPath := filepath.Join(dir, "credentials.db"), filepath.Join(dir, "master.key")
			before, _ := os.ReadFile(dbPath)
			key, _ := os.ReadFile(keyPath)
			switch kind {
			case "missing":
				os.Remove(keyPath)
			case "wrong":
				key[0] ^= 1
				os.WriteFile(keyPath, key, 0o600)
			case "truncated":
				os.WriteFile(keyPath, key[:8], 0o600)
			}
			if opened, err := Open(dir, nil); err == nil {
				opened.Close()
				t.Fatal("opened database without its valid key")
			}
			after, _ := os.ReadFile(dbPath)
			if sha256.Sum256(before) != sha256.Sum256(after) {
				t.Fatal("replaced existing credential database")
			}
			if kind == "missing" {
				if _, err := os.Stat(keyPath); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("silently generated a replacement key")
				}
			}
		})
	}
}

func TestLegacyMigrationRunsOnceAndDeletionDoesNotResurrectBackup(t *testing.T) {
	dir := t.TempDir()
	legacy := &legacyReader{values: map[string]string{"profile.one": "fixture-secret"}}
	s := openStore(t, dir, legacy)
	for _, account := range []string{"profile.one", "profile.empty"} {
		if got, err := s.Get(account); err != nil || got != legacy.values[account] {
			t.Fatalf("migration failed: %v", err)
		}
	}
	if legacy.calls != 2 {
		t.Fatalf("legacy read count = %d", legacy.calls)
	}
	s.Close()
	s = openStore(t, dir, legacy)
	legacy.err = errors.New("must not access Keychain after migration")
	for _, account := range []string{"profile.one", "profile.empty"} {
		if _, err := s.Get(account); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Delete("profile.one"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s = openStore(t, dir, legacy)
	if got, err := s.Get("profile.one"); err != nil || got != "" || legacy.calls != 2 {
		t.Fatalf("deleted credential re-imported: %v, calls %d", err, legacy.calls)
	}
	if legacy.values["profile.one"] != "fixture-secret" {
		t.Fatal("modified old Keychain backup")
	}
}

func TestDeniedAndInterruptedMigrationsNeverPromptAgain(t *testing.T) {
	for _, interrupted := range []bool{false, true} {
		dir := t.TempDir()
		legacy := &legacyReader{err: errors.New("user denied authorization")}
		s := openStore(t, dir, legacy)
		if interrupted {
			s.db.Execute(context.Background(), `INSERT INTO credentials(account,state) VALUES('profile.one','pending')`)
		}
		if _, err := s.Get("profile.one"); !errors.Is(err, ErrMigration) {
			t.Fatalf("missing migration failure: %v", err)
		}
		calls := legacy.calls
		s.Close()
		s = openStore(t, dir, legacy)
		if _, err := s.Get("profile.one"); !errors.Is(err, ErrMigration) || legacy.calls != calls {
			t.Fatal("repeated Keychain authorization on restart")
		}
		if err := s.Set("profile.one", "replacement-key"); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Get("profile.one"); err != nil || got != "replacement-key" {
			t.Fatalf("could not replace failed migration: %v", err)
		}
	}
}

func TestSettingsKeepFailedMigrationAndDoNotPersistPlaintext(t *testing.T) {
	dir := t.TempDir()
	legacy := &legacyReader{values: map[string]string{"profile.one": `{"apiKey":"fixture-secret"}`}}
	vault := openStore(t, filepath.Join(dir, "credentials"), legacy)
	path := filepath.Join(dir, "settings.json")
	store := settings.NewStoreWithCredentials(path, vault)
	next := settings.Defaults()
	next.ServiceProviders.Profiles = []providers.Profile{{ID: "one"}}
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	// A saved empty value is intentionally empty, not a migration candidate.
	if got := settings.NewStoreWithCredentials(path, vault).Get(); got.ServiceProviders.Profiles[0].APIKey != "" {
		t.Fatal("explicitly empty credential imported old backup")
	}
	// A pre-existing settings profile without a local row is migrated once.
	vault.db.Execute(context.Background(), `DELETE FROM credentials WHERE account='profile.one'`)
	store = settings.NewStoreWithCredentials(path, vault)
	next = store.Get()
	if next.ServiceProviders.Profiles[0].APIKey != "fixture-secret" {
		t.Fatal("settings did not hydrate migrated key")
	}
	next.Language = "zh-CN"
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if bytes.Contains(data, []byte("fixture-secret")) {
		t.Fatal("settings JSON leaked secret")
	}
	vault.db.Execute(context.Background(), `DELETE FROM credentials WHERE account='profile.one'`)
	legacy.err = errors.New("locked")
	store = settings.NewStoreWithCredentials(path, vault)
	next = store.Get()
	if len(store.CredentialsUnavailable()) != 1 {
		t.Fatal("failed migration not marked unavailable")
	}
	next.Language = "en"
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	if _, err := vault.Get("profile.one"); !errors.Is(err, ErrMigration) {
		t.Fatal("unrelated settings edit overwrote failed migration")
	}
}
