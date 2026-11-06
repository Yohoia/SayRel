package app

import "github.com/yohoia/mygo-sayrel/native"

// Preserve unavailable credentials when the local database/key cannot be
// opened, and surface the actual recovery error when the user tries to save.
type unavailableCredentials struct{ err error }

func (s unavailableCredentials) Get(string) (string, error) { return "", s.err }
func (s unavailableCredentials) Set(string, string) error   { return s.err }
func (s unavailableCredentials) Delete(string) error        { return s.err }

// Read old credentials once for migration; never write/delete Keychain items.
type legacyKeychainCredentials struct {
	service string
}

func (k legacyKeychainCredentials) Get(account string) (string, error) {
	return native.KeychainGet(k.service, account)
}
