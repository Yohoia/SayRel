// Package credentials stores provider secrets as authenticated ciphertext in
// SQLite. The user explicitly chose a local key file instead of Keychain.
package credentials

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo/plugins/sqlite"
)

var (
	ErrKeyMissing = errors.New("本地凭据加密文件 master.key 丢失，请从备份恢复；原数据库未被覆盖")
	ErrUnreadable = errors.New("本地凭据无法解密，请检查 master.key 与数据库是否来自同一份备份")
	ErrMigration  = errors.New("旧钥匙串凭据未完成迁移，请重新输入对应服务商的密钥；旧记录已保留")
)

// Reader is used only to import old Keychain entries. Set/Delete never touch it.
type Reader interface {
	Get(account string) (string, error)
}

type Store struct {
	mu     sync.Mutex
	db     *sqlite.DB
	aead   cipher.AEAD
	legacy Reader
}

// Open uses dir/credentials.db and dir/master.key. A missing or invalid key
// never replaces an existing database. legacy may be nil for a fresh install.
func Open(dir string, legacy Reader) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := privatePath(dir, true); err != nil {
		return nil, err
	}
	keyPath, dbPath := filepath.Join(dir, "master.key"), filepath.Join(dir, "credentials.db")
	key, err := loadKey(keyPath, dbPath)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := privatePath(dbPath, false); err != nil {
		return nil, err
	}
	db, err := sqlite.Open(context.Background(), dbPath, sqlite.OpenOptions{})
	if err != nil {
		return nil, fmt.Errorf("打开本地凭据数据库失败: %w", err)
	}
	s := &Store{db: db, aead: aead, legacy: legacy}
	if err := s.initialize(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func privatePath(path string, dir bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || (dir && !info.IsDir()) || (!dir && !info.Mode().IsRegular()) {
		return errors.New("本地凭据路径必须是普通文件或目录，不能是符号链接")
	}
	mode := os.FileMode(0o600)
	if dir {
		mode = 0o700
	}
	return os.Chmod(path, mode)
}

func loadKey(keyPath, dbPath string) ([]byte, error) {
	if _, err := os.Lstat(keyPath); err == nil {
		if err := privatePath(keyPath, false); err != nil {
			return nil, err
		}
		key, err := os.ReadFile(keyPath)
		if err != nil || len(key) != 32 {
			clear(key)
			return nil, ErrUnreadable
		}
		return key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if info, err := os.Lstat(dbPath); err == nil && info.Size() > 0 {
		return nil, ErrKeyMissing
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		clear(key)
		return loadKey(keyPath, dbPath)
	}
	if err != nil {
		clear(key)
		return nil, err
	}
	_, writeErr := f.Write(key)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		clear(key)
		return nil, err
	}
	return key, nil
}

func (s *Store) initialize() error {
	ctx := context.Background()
	for _, sql := range []string{
		`CREATE TABLE IF NOT EXISTS credentials (account TEXT PRIMARY KEY NOT NULL, state TEXT NOT NULL CHECK(state IN ('ready','empty','pending')), value BLOB)`,
		`CREATE TABLE IF NOT EXISTS metadata (name TEXT PRIMARY KEY NOT NULL, value BLOB NOT NULL)`,
	} {
		if _, err := s.db.Execute(ctx, sql); err != nil {
			return err
		}
	}
	rows, err := s.db.Query(ctx, `SELECT value FROM metadata WHERE name='key-check'`)
	if err != nil {
		return err
	}
	if len(rows.Values) == 0 {
		n, err := s.db.Query(ctx, `SELECT COUNT(*) FROM credentials`)
		if err != nil {
			return err
		}
		if n.Values[0][0].(int64) != 0 {
			return ErrUnreadable
		}
		value, err := s.seal("@key-check", "SayRel credentials v1")
		if err != nil {
			return err
		}
		if _, err = s.db.Execute(ctx, `INSERT OR IGNORE INTO metadata(name,value) VALUES('key-check',?)`, value); err != nil {
			return err
		}
		rows, err = s.db.Query(ctx, `SELECT value FROM metadata WHERE name='key-check'`)
		if err != nil {
			return err
		}
	}
	value, err := s.unseal("@key-check", rows.Values[0][0])
	if err != nil || value != "SayRel credentials v1" {
		return ErrUnreadable
	}
	return nil
}

// Version and account are authenticated, preventing cross-provider substitution.
func (s *Store) seal(account, value string) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	data := append([]byte{1}, nonce...)
	return s.aead.Seal(data, nonce, []byte(value), []byte("sayrel.credentials.v1:"+account)), nil
}

func (s *Store) unseal(account string, raw any) (string, error) {
	data, ok := raw.([]byte)
	n := s.aead.NonceSize()
	if !ok || len(data) < 1+n+s.aead.Overhead() || data[0] != 1 {
		return "", ErrUnreadable
	}
	plain, err := s.aead.Open(nil, data[1:1+n], data[1+n:], []byte("sayrel.credentials.v1:"+account))
	if err != nil {
		return "", ErrUnreadable
	}
	defer clear(plain)
	return string(plain), nil
}

func (s *Store) Get(account string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.get(account)
}

func (s *Store) get(account string) (string, error) {
	ctx := context.Background()
	rows, err := s.db.Query(ctx, `SELECT state,value FROM credentials WHERE account=?`, account)
	if err != nil {
		return "", err
	}
	if len(rows.Values) != 0 {
		switch rows.Values[0][0] {
		case "ready":
			return s.unseal(account, rows.Values[0][1])
		case "empty":
			return "", nil
		default:
			return "", ErrMigration
		}
	}
	if s.legacy == nil {
		return "", nil
	}
	// Commit before calling Keychain: even a denied prompt or an interrupted
	// migration must not cause an authorization loop on subsequent launches.
	result, err := s.db.Execute(ctx, `INSERT OR IGNORE INTO credentials(account,state) VALUES(?,'pending')`, account)
	if err != nil {
		return "", err
	}
	if result.Changes == 0 {
		return s.get(account)
	}
	value, err := s.legacy.Get(account)
	if err != nil {
		return "", ErrMigration
	}
	if err := s.set(account, value); err != nil {
		return "", err
	}
	// Verify the committed ciphertext before exposing the migrated value.
	got, err := s.get(account)
	if err != nil || got != value {
		return "", ErrUnreadable
	}
	return got, nil
}

func (s *Store) Set(account, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.set(account, value)
}

func (s *Store) set(account, value string) error {
	state := "empty"
	var encrypted []byte
	if value != "" {
		state = "ready"
		var err error
		encrypted, err = s.seal(account, value)
		if err != nil {
			return err
		}
	}
	_, err := s.db.Execute(context.Background(), `INSERT INTO credentials(account,state,value) VALUES(?,?,?) ON CONFLICT(account) DO UPDATE SET state=excluded.state,value=excluded.value`, account, state, encrypted)
	return err
}

// Keep a non-secret tombstone so deleting a local key never imports its old
// Keychain backup again. The backup itself is intentionally left untouched.
func (s *Store) Delete(account string) error { return s.Set(account, "") }

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.db.Close()
}
