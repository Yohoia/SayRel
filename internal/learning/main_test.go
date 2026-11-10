package learning

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

func TestMain(m *testing.M) {
	if res, err := filepath.Abs(filepath.Join("..", "..", "resources")); err == nil {
		mygo.App.SetPath(mygo.PathResources, res)
	}
	os.Exit(m.Run())
}
