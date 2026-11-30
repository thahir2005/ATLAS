package incident

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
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

	for key, item := range m.incidents {
		if item.ID != key {
			return nil, fmt.Errorf("invalid incident store entry %q: ID mismatch", key)
		}
		switch string(item.Status) {
		case "OPEN", "ACKNOWLEDGED", "RESOLVED":
		default:
			return nil, fmt.Errorf("invalid incident store entry %q: unknown status %q", key, item.Status)
		}
		if strings.TrimSpace(item.Incident.Region) == "" ||
			strings.TrimSpace(item.Incident.Component) == "" ||
			item.OpenedAt.IsZero() {
			return nil, fmt.Errorf("invalid incident store entry %q: missing required fields", key)
		}
		if key != incidentKey(item.Incident.Region, item.Incident.Component) {
			return nil, fmt.Errorf("invalid incident store entry %q: identity mismatch", key)
		}
		if item.AcknowledgedAt != nil && item.AcknowledgedAt.Before(item.OpenedAt) {
			return nil, fmt.Errorf("invalid incident store entry %q: acknowledgement precedes opening", key)
		}
		if item.ResolvedAt != nil && item.ResolvedAt.Before(item.OpenedAt) {
			return nil, fmt.Errorf("invalid incident store entry %q: resolution precedes opening", key)
		}
		if item.Status == "ACKNOWLEDGED" && item.AcknowledgedAt == nil {
			return nil, fmt.Errorf("invalid incident store entry %q: acknowledgement timestamp missing", key)
		}
		if item.Status == "RESOLVED" &&
			(item.ResolvedAt == nil || strings.TrimSpace(item.ResolutionEvidence) == "") {
			return nil, fmt.Errorf("invalid incident store entry %q: resolution details missing", key)
		}
		if item.Status != "RESOLVED" &&
			(item.ResolvedAt != nil || item.ResolutionEvidence != "") {
			return nil, fmt.Errorf("invalid incident store entry %q: unexpected resolution details", key)
		}
		if !item.Incident.RequiresHumanApproval ||
			item.Incident.ExecutionAllowed ||
			item.Incident.AutomaticFailover {
			return nil, fmt.Errorf("invalid incident store entry %q: unsafe recovery flags", key)
		}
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

	// The rename is the commit point. Directory syncing is best-effort:
	// returning an error after rename could trigger an in-memory rollback
	// even though the new state is already visible on disk.
	directory, err := os.Open(dir)
	if err == nil {
		_ = directory.Sync()
		_ = directory.Close()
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
