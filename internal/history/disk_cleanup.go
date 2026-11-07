package history

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	AudioDiskLimit = int64(3 * 1024 * 1024 * 1024)
	AudioDiskGoal  = int64(2 * 1024 * 1024 * 1024)
)

// CleanupAudioDisk follows Typeless's ac/Zf/tm (main.index:14801): trim
// the oldest recordings only above 3 GiB, until at most 2 GiB remains.
// A current capture is excluded by the caller for safe local recording.
func (s *Store) CleanupAudioDisk(ctx context.Context, dir, activeID string) (int, error) {
	return s.cleanupAudioDisk(ctx, dir, activeID, AudioDiskLimit, AudioDiskGoal)
}

func (s *Store) cleanupAudioDisk(ctx context.Context, dir, activeID string, limit, goal int64) (int, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	type recordingFile struct {
		path, id string
		size     int64
		created  time.Time
	}
	files := make([]recordingFile, 0, len(entries))
	var total int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		id := strings.SplitN(entry.Name(), ".", 2)[0]
		total += info.Size()
		if activeID != "" && id == activeID {
			continue
		}
		files = append(files, recordingFile{filepath.Join(dir, entry.Name()), id, info.Size(), recordingBirthtime(info)})
	}
	if total <= limit {
		return 0, nil
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].created.Before(files[j].created) })
	removed := 0
	var failures []error
	for _, file := range files {
		if total <= goal {
			break
		}
		if err := ctx.Err(); err != nil {
			return removed, err
		}
		if err := os.Remove(file.path); err != nil && !os.IsNotExist(err) {
			failures = append(failures, err)
			continue
		}
		total -= file.size
		removed++
		// Preserve text and the original path, matching Typeless's archived
		// record rather than deleting its history entry.
		_, err := s.db.Execute(ctx, `UPDATE history_v2 SET status = ?, debug_info = NULL,
			audio_context = NULL, updated_at = ? WHERE id = ?`, StatusArchived,
			time.Now().UTC().Format(time.RFC3339Nano), file.id)
		if err != nil {
			failures = append(failures, err)
		}
	}
	return removed, errors.Join(failures...)
}
