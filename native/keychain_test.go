package native

import "testing"

func TestKeychainReadDistinguishesMissingFromDenied(t *testing.T) {
	for _, status := range []int32{-25293, -25308, -128, -26275} {
		if value, err := keychainReadResult("", status); err == nil || value != "" {
			t.Errorf("failure status %d treated as missing", status)
		}
	}
	if _, err := keychainReadResult("", -25300); err != nil {
		t.Fatal("missing item must remain an empty credential")
	}
	if value, err := keychainReadResult("fixture", 0); err != nil || value != "fixture" {
		t.Fatal("successful read failed")
	}
}
