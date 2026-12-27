//go:build (!windows && !linux) || android

package platform

// Secrets relies on the database file's permissions until this platform has a
// keystore implementation.
type Secrets struct{}

func (Secrets) Seal(data []byte) ([]byte, error) { return data, nil }
func (Secrets) Open(data []byte) ([]byte, error) { return data, nil }
