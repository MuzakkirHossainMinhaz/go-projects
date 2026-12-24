package notes

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteRemovesVaultNote(t *testing.T) {
	oldVault := vaultDir
	vaultDir = t.TempDir()
	t.Cleanup(func() { vaultDir = oldVault })

	path := filepath.Join(vaultDir, "meeting.md")
	if err := os.WriteFile(path, []byte("notes"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Delete(path); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted note still exists or stat failed unexpectedly: %v", err)
	}
}

func TestDeleteRejectsPathsOutsideVault(t *testing.T) {
	root := t.TempDir()
	oldVault := vaultDir
	vaultDir = filepath.Join(root, "vault")
	t.Cleanup(func() { vaultDir = oldVault })
	if err := os.MkdirAll(vaultDir, 0o700); err != nil {
		t.Fatal(err)
	}

	outsidePath := filepath.Join(root, "outside.md")
	if err := os.WriteFile(outsidePath, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Delete(outsidePath); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("Delete(outside path) error = %v, want %v", err, ErrInvalidPath)
	}
	if _, err := os.Stat(outsidePath); err != nil {
		t.Fatalf("outside file was changed: %v", err)
	}
}

func TestDeleteRejectsNestedPaths(t *testing.T) {
	oldVault := vaultDir
	vaultDir = t.TempDir()
	t.Cleanup(func() { vaultDir = oldVault })

	nestedDir := filepath.Join(vaultDir, "nested")
	if err := os.Mkdir(nestedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(nestedDir, "note.md")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Delete(path); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("Delete(nested path) error = %v, want %v", err, ErrInvalidPath)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("nested file was changed: %v", err)
	}
}
