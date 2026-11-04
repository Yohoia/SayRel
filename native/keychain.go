package native

import "sync"

var keychainOnce sync.Once
var keychainErr error

var (
	keychainFreeString func(*byte)
	keychainSetFn      func(service, account, value string) int32
	keychainGetFn      func(service, account string) *byte
	keychainDeleteFn   func(service, account string) int32
)

func loadKeychain() error {
	keychainOnce.Do(func() {
		l, err := load("KeychainHelper")
		if err != nil {
			keychainErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"freeString", &keychainFreeString},
			{"keychainSet", &keychainSetFn},
			{"keychainGet", &keychainGetFn},
			{"keychainDelete", &keychainDeleteFn},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				keychainErr = err
				return
			}
		}
		if freeString == nil {
			freeString = keychainFreeString
		}
	})
	return keychainErr
}

// KeychainSet upserts a generic password for service + account.
func KeychainSet(service, account, value string) int32 {
	if err := loadKeychain(); err != nil {
		return -1
	}
	return keychainSetFn(service, account, value)
}

// KeychainGet reads a generic password for service + account. A missing item
// returns an empty string with no error.
func KeychainGet(service, account string) (string, error) {
	if err := loadKeychain(); err != nil {
		return "", err
	}
	return copyCString(keychainGetFn(service, account)), nil
}

// KeychainDelete removes a generic password. Missing items count as success.
func KeychainDelete(service, account string) int32 {
	if err := loadKeychain(); err != nil {
		return -1
	}
	return keychainDeleteFn(service, account)
}
