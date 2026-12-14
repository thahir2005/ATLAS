package incident

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type LifecycleStatus string

const (
	Open         LifecycleStatus = "OPEN"
	Acknowledged LifecycleStatus = "ACKNOWLEDGED"
	Resolved     LifecycleStatus = "RESOLVED"
)

type ManagedIncident struct {
	ID                 string          `json:"id"`
	Incident           Incident        `json:"incident"`
	Status             LifecycleStatus `json:"status"`
	OpenedAt           time.Time       `json:"opened_at"`
	AcknowledgedAt     *time.Time      `json:"acknowledged_at,omitempty"`
	ResolvedAt         *time.Time      `json:"resolved_at,omitempty"`
	ResolutionEvidence string          `json:"resolution_evidence,omitempty"`
}

type Manager struct {
	mu        sync.RWMutex
	incidents map[string]ManagedIncident
	storePath string
}

func NewManager() *Manager {
	return &Manager{incidents: make(map[string]ManagedIncident)}
}

func incidentKey(region, component string) string {
	return strings.ToLower(strings.TrimSpace(region)) + "/" +
		strings.ToLower(strings.TrimSpace(component))
}

func (m *Manager) Open(incident Incident, now time.Time) (ManagedIncident, bool, error) {
	if strings.TrimSpace(incident.Region) == "" ||
		strings.TrimSpace(incident.Component) == "" {
		return ManagedIncident{}, false, fmt.Errorf("incident region and component are required")
	}
	if now.IsZero() {
		return ManagedIncident{}, false, fmt.Errorf("opening time is required")
	}
	if !incident.RequiresHumanApproval || incident.ExecutionAllowed || incident.AutomaticFailover {
		return ManagedIncident{}, false, fmt.Errorf("incident violates recovery safety policy")
	}

	key := incidentKey(incident.Region, incident.Component)
	m.mu.Lock()
	defer m.mu.Unlock()

	release, err := m.lockAndReloadLocked()
	if err != nil {
		return ManagedIncident{}, false, err
	}
	defer release()

	if existing, ok := m.incidents[key]; ok && existing.Status != Resolved {
		previous := existing
		existing.Incident.Evidence = incident.Evidence
		existing.Incident.Severity = incident.Severity
		existing.Incident.Summary = incident.Summary
		m.incidents[key] = existing
		if err := m.persistLocked(); err != nil {
			m.incidents[key] = previous
			return ManagedIncident{}, false, err
		}
		return existing, false, nil
	}

	managed := ManagedIncident{
		ID: key, Incident: incident, Status: Open, OpenedAt: now.UTC(),
	}
	m.incidents[key] = managed
	if err := m.persistLocked(); err != nil {
		delete(m.incidents, key)
		return ManagedIncident{}, false, err
	}
	return managed, true, nil
}

func (m *Manager) Acknowledge(region, component string, now time.Time) (ManagedIncident, error) {
	if now.IsZero() {
		return ManagedIncident{}, fmt.Errorf("acknowledgement time is required")
	}
	key := incidentKey(region, component)

	m.mu.Lock()
	defer m.mu.Unlock()

	release, err := m.lockAndReloadLocked()
	if err != nil {
		return ManagedIncident{}, err
	}
	defer release()

	item, ok := m.incidents[key]
	if !ok || item.Status == Resolved {
		return ManagedIncident{}, fmt.Errorf("active incident not found")
	}
	if now.Before(item.OpenedAt) {
		return ManagedIncident{}, fmt.Errorf("acknowledgement time cannot precede incident opening")
	}
	if item.Status == Open {
		t := now.UTC()
		item.AcknowledgedAt = &t
		item.Status = Acknowledged
		m.incidents[key] = item
		if err := m.persistLocked(); err != nil {
			item.Status = Open
			item.AcknowledgedAt = nil
			m.incidents[key] = item
			return ManagedIncident{}, err
		}
	}
	return item, nil
}

func (m *Manager) Resolve(region, component, evidence string, now time.Time) (ManagedIncident, error) {
	if strings.TrimSpace(evidence) == "" || now.IsZero() {
		return ManagedIncident{}, fmt.Errorf("resolution evidence and time are required")
	}
	key := incidentKey(region, component)

	m.mu.Lock()
	defer m.mu.Unlock()

	release, err := m.lockAndReloadLocked()
	if err != nil {
		return ManagedIncident{}, err
	}
	defer release()

	item, ok := m.incidents[key]
	if !ok || item.Status == Resolved {
		return ManagedIncident{}, fmt.Errorf("active incident not found")
	}
	if now.Before(item.OpenedAt) {
		return ManagedIncident{}, fmt.Errorf("resolution time cannot precede incident opening")
	}
	if item.AcknowledgedAt != nil && now.Before(*item.AcknowledgedAt) {
		return ManagedIncident{}, fmt.Errorf("resolution time cannot precede acknowledgement")
	}
	previous := item
	t := now.UTC()
	item.Status = Resolved
	item.ResolvedAt = &t
	item.ResolutionEvidence = evidence
	m.incidents[key] = item
	if err := m.persistLocked(); err != nil {
		m.incidents[key] = previous
		return ManagedIncident{}, err
	}
	return item, nil
}

func (m *Manager) Get(region, component string) (ManagedIncident, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.incidents[incidentKey(region, component)]
	return item, ok
}
