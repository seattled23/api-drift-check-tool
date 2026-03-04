package models

// ChangeType represents the severity/type of an API change.
type ChangeType int

const (
	// Breaking changes indicate a change that may break clients.
	Breaking ChangeType = iota
	// Safe changes are additions or relaxations that are non-breaking.
	Safe
	// Info represents informational/neutral changes.
	Info
)

// Change describes a single detected difference between two API specs.
type Change struct {
	ID      string     `json:"id" yaml:"id"`
	Path    string     `json:"path" yaml:"path"`
	Level   ChangeType `json:"level" yaml:"level"`
	Message string     `json:"message" yaml:"message"`
}

// DiffReport holds a set of Changes and a human-readable summary.
type DiffReport struct {
	Changes []Change `json:"changes" yaml:"changes"`
	Summary string   `json:"summary" yaml:"summary"`
}
