package tests

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New builds the real application over a private copy of the repo's demo.sqlite.
func New(t testing.TB) *laraveltest.Client {
	t.Helper()
	data, err := os.ReadFile("../../../demo.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "demo.sqlite")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_DEBUG":    "false",
		"DATABASE_URL": "sqlite://" + path,
	}))
}
