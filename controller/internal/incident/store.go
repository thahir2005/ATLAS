package incident

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func NewPersistentManager(path string) (*Manager, error) {
	if path == "" {
		return nil, fmt.Errorf("incident store path is required")
	}

	m := NewManager()
	m.storePath = path

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read incident store: %w", err)
	}
	if err := json.Unmarshal(data, &m.incidents); err != nil {
		return nil, fmt.Errorf("decode incident store: %w", err)
	}
	if m.incidents == nil {
		m.incidents = make(map[string]ManagedIncident)
	}
	return m, nil
}

func (m *Manager) persistLocked() error {
	if m.storePath == "" {
		return nil
	}

	data, err := json.MarshalIndent(m.incidents, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(m.storePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".incidents-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, m.storePath); err != nil {
		return err
	}
	return nil
}

func (m *Manager) List() []ManagedIncident {
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := make([]ManagedIncident, 0, len(m.incidents))
	for _, item := range m.incidents {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}
