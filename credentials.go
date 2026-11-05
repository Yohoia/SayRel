package main

// Preserve unavailable credentials when the local database/key cannot be
// opened, and surface the actual recovery error when the user tries to save.
type unavailableCredentials struct{ err error }

func (s unavailableCredentials) Get(string) (string, error) { return "", s.err }
func (s unavailableCredentials) Set(string, string) error   { return s.err }
func (s unavailableCredentials) Delete(string) error        { return s.err }
