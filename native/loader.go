package native

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// lib is a loaded Swift helper dylib.
type lib struct {
	handle uintptr
}

var (
	libsMu sync.Mutex
	libs   = map[string]*lib{}
)

// load opens lib<name>.dylib once and caches the handle.
func load(name string) (*lib, error) {
	libsMu.Lock()
	defer libsMu.Unlock()
	if l, ok := libs[name]; ok {
		return l, nil
	}
	if runtime.GOOS != "darwin" {
		return nil, fmt.Errorf("native: helpers only run on darwin")
	}
	path, err := helperPath(name)
	if err != nil {
		return nil, err
	}
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("native: dlopen %s: %w", path, err)
	}
	l := &lib{handle: handle}
	libs[name] = l
	return l, nil
}

// sym binds a C symbol to fn, returning an error instead of panicking.
func (l *lib) sym(fn any, name string) error {
	ptr, err := purego.Dlsym(l.handle, name)
	if err != nil {
		return fmt.Errorf("native: %s: %w", name, err)
	}
	purego.RegisterFunc(fn, ptr)
	return nil
}

// helperPath finds a dylib among the app's resources. Packaged macOS apps
// merge resources/darwin into the bundle's Resources directory, so the
// library lives at lib/<file>; go run, go test and mygo dev keep the
// darwin/ prefix.
func helperPath(name string) (string, error) {
	res, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return "", err
	}
	file := "lib" + name + ".dylib"
	for _, p := range []string{
		filepath.Join(res, "lib", file),
		filepath.Join(res, "darwin", "lib", file),
	} {
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
			return p, nil
		}
	}
	return "", fmt.Errorf("native: %s not found in resources", file)
}

func boolInt32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// goString copies a null-terminated C string into a Go string. It is only
// safe while the source memory is valid (Swift callbacks use withCString).
func goString(p *byte) string {
	if p == nil {
		return ""
	}
	const max = 1 << 20
	var buf []byte
	for i := 0; i < max; i++ {
		b := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if b == 0 {
			return string(buf)
		}
		buf = append(buf, b)
	}
	return string(buf)
}

// copyCString copies a malloc'd C string and releases it via freeString.
func copyCString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	s := goString(ptr)
	if freeString != nil {
		freeString(ptr)
	}
	return s
}

// freeString is bound once from UtilHelper; every helper exports the same
// symbol wrapping libc's free.
var freeString func(*byte)
