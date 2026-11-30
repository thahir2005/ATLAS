package incident

import (
	"fmt"
	"strings"
	"time"
)

type Severity string

const (
	Info     Severity = "INFO"
	Warning  Severity = "WARNING"
	Critical Severity = "CRITICAL"
)

type Observation struct {
	Region     string    `json:"region"`
	Component  string    `json:"component"`
	Status     string    `json:"status"`
	Healthy    bool      `json:"healthy"`
	Severity   Severity  `json:"severity"`
	ObservedAt time.Time `json:"observed_at"`
	StatusCode int       `json:"status_code,omitempty"`
	LatencyMS  float64   `json:"latency_ms"`
	Error      string    `json:"error,omitempty"`
}

type Incident struct {
	Region                string      `json:"region"`
	Component             string      `json:"component"`
	Severity              Severity    `json:"severity"`
	Summary               string      `json:"summary"`
	Evidence              Observation `json:"evidence"`
	RecommendedActions    []string    `json:"recommended_actions"`
	RequiresHumanApproval bool        `json:"requires_human_approval"`
	ExecutionAllowed      bool        `json:"execution_allowed"`
	AutomaticFailover     bool        `json:"automatic_failover"`
}

type Report struct {
	GeneratedAt         time.Time  `json:"generated_at"`
	TotalObservations   int        `json:"total_observations"`
	HealthyObservations int        `json:"healthy_observations"`
	Incidents           []Incident `json:"incidents"`
}

func BuildReport(observations []Observation, generatedAt time.Time) (Report, error) {
	if generatedAt.IsZero() {
		return Report{}, fmt.Errorf("report generation time is required")
	}

	report := Report{
		GeneratedAt:       generatedAt.UTC(),
		TotalObservations: len(observations),
		Incidents:         []Incident{},
	}

	for i, observation := range observations {
		if strings.TrimSpace(observation.Region) == "" {
			return Report{}, fmt.Errorf("observation %d: region is required", i)
		}
		if strings.TrimSpace(observation.Component) == "" {
			return Report{}, fmt.Errorf("observation %d: component is required", i)
		}
		if strings.TrimSpace(observation.Status) == "" {
			return Report{}, fmt.Errorf("observation %d: status is required", i)
		}
		if observation.ObservedAt.IsZero() {
			return Report{}, fmt.Errorf("observation %d: observation time is required", i)
		}
		if observation.LatencyMS < 0 {
			return Report{}, fmt.Errorf("observation %d: latency cannot be negative", i)
		}

		if observation.Healthy {
			report.HealthyObservations++
			continue
		}

		switch observation.Severity {
		case Warning, Critical:
		default:
			return Report{}, fmt.Errorf(
				"observation %d: unhealthy observation requires WARNING or CRITICAL severity", i,
			)
		}

		summary := fmt.Sprintf(
			"%s is unhealthy in region %s",
			observation.Component,
			observation.Region,
		)

		if observation.Error != "" {
			summary += ": " + observation.Error
		}

		report.Incidents = append(report.Incidents, Incident{
			Region:    observation.Region,
			Component: observation.Component,
			Severity:  observation.Severity,
			Summary:   summary,
			Evidence:  observation,
			RecommendedActions: []string{
				"Inspect the affected component logs and recent events",
				"Verify component dependencies and network connectivity",
				"Collect fresh health observations before deciding on remediation",
				"Obtain human approval before executing any recovery action",
			},
			RequiresHumanApproval: true,
			ExecutionAllowed:      false,
			AutomaticFailover:     false,
		})
	}

	return report, nil
}
