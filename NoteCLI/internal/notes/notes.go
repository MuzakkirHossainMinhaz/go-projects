package notes

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

var vaultDir = defaultVaultDir()

var (
	ErrExists      = errors.New("note already exists")
	ErrInvalidName = errors.New("invalid note name")
	ErrInvalidPath = errors.New("invalid note path")
)

type Note struct {
	Name     string
	Path     string
	Modified time.Time
}

func Dir() string {
	return vaultDir
}

func Ensure() error {
	return os.MkdirAll(vaultDir, 0o750)
}

func List() ([]Note, error) {
	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		return nil, err
	}

	notes := make([]Note, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		notes = append(notes, Note{
			Name:     entry.Name(),
			Path:     filepath.Join(vaultDir, entry.Name()),
			Modified: info.ModTime(),
		})
	}

	return notes, nil
}

func Create(name string) (Note, error) {
	clean := Sanitize(name)
	if clean == "" {
		return Note{}, ErrInvalidName
	}

	path := filepath.Join(vaultDir, clean+".md")
	if _, err := os.Stat(path); err == nil {
		return Note{}, ErrExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return Note{}, err
	}

	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return Note{}, err
	}

	return Note{
		Name:     filepath.Base(path),
		Path:     path,
		Modified: time.Now(),
	}, nil
}

func Read(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func Write(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func Delete(path string) error {
	vault, err := filepath.Abs(vaultDir)
	if err != nil {
		return err
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(vault, target)
	if err != nil {
		return err
	}
	if relative == "." || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) ||
		filepath.IsAbs(relative) || filepath.Dir(relative) != "." {
		return ErrInvalidPath
	}

	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return ErrInvalidPath
	}
	return os.Remove(target)
}

func Sanitize(name string) string {
	name = strings.TrimSpace(name)
	if strings.HasSuffix(strings.ToLower(name), ".md") {
		name = name[:len(name)-len(".md")]
	}

	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\\<>:"|?*`, r) {
			return '-'
		}
		return r
	}, name)

	name = strings.TrimRight(name, " .")
	if name == "" || name == "." || name == ".." {
		return ""
	}
	return name
}

func defaultVaultDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Error getting home directory", err)
	}
	return filepath.Join(homeDir, ".notecli")
}
