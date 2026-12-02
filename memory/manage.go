package memory

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/lucasnevespereira/nevinho/safeio"
)

// Entries returns saved memories in their existing order.
func Entries(configDir string) []string {
	content := Load(configDir)
	if content == "" {
		return nil
	}

	var entries []string
	for _, line := range strings.Split(content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			entries = append(entries, line)
		}
	}
	return entries
}

// Update replaces one memory using its 1-based index.
func Update(configDir string, index int, entry string) error {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return fmt.Errorf("memory cannot be empty")
	}

	entries := Entries(configDir)
	if index < 1 || index > len(entries) {
		return fmt.Errorf("memory index must be between 1 and %d", len(entries))
	}

	for i, existing := range entries {
		if i != index-1 && existing == entry {
			return fmt.Errorf("that memory already exists")
		}
	}

	entries[index-1] = entry
	return writeEntries(configDir, entries)
}

// Delete removes one memory using its 1-based index.
func Delete(configDir string, index int) error {
	entries := Entries(configDir)
	if index < 1 || index > len(entries) {
		return fmt.Errorf("memory index must be between 1 and %d", len(entries))
	}

	entries = append(entries[:index-1], entries[index:]...)
	return writeEntries(configDir, entries)
}

func writeEntries(configDir string, entries []string) error {
	content := strings.Join(entries, "\n")
	if len(entries) > 0 {
		content += "\n"
	}

	return safeio.WriteFile(
		filepath.Join(configDir, fileName),
		[]byte(content),
		0o644,
	)
}
