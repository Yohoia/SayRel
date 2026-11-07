//go:build !darwin

package history

import (
	"os"
	"time"
)

func recordingBirthtime(info os.FileInfo) time.Time { return info.ModTime() }
