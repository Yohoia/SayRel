package history

import (
	"context"
	"errors"
	"io"
	"os"
)

// OpenAudio always resolves the saved path from the database, as the source
// history IPC does; callers never supply an arbitrary filesystem path.
func (s *Store) OpenAudio(ctx context.Context, id string) (io.ReadSeekCloser, error) {
	r, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errors.New("This recording is no longer available")
	}
	if r.AudioLocalPath == "" {
		return nil, errors.New("No audio was saved for this recording")
	}
	f, err := os.Open(r.AudioLocalPath)
	if err != nil {
		return nil, errors.New("The saved audio file is no longer available")
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("The saved audio file is no longer available")
	}
	return f, nil
}
