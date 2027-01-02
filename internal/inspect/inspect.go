// Package inspect tells, for each kind of Kubernetes resource Kogg creates,
// its health and its observations, from plain Kubernetes objects. It knows
// nothing of Kogg's API or of the types of components (ADR-0021).
package inspect

import "maps"

// Inspection is what Kogg makes of one resource: its health, and its
// observations for people to read.
type Inspection struct {
	Health
	// Observations are short facts about what runs, by name, such as the
	// replicas of a Deployment.
	Observations map[string]string
}

// Health tells whether a resource is ready, and if not, why.
type Health struct {
	// Ready tells whether the resource runs what was last applied.
	Ready bool
	// Message says why the resource isn't ready, for people. It is empty
	// when the resource is ready.
	Message string
}

// withCause ends the message with the cause, if there is one.
func withCause(message, cause string) string {
	if cause == "" {
		return message
	}
	return message + ": " + cause
}

// Merge gathers the observations of several resources into new ones, and
// leaves them unchanged. When two name the same fact, the later one wins.
func Merge(observations ...map[string]string) map[string]string {
	merged := map[string]string{}
	for _, o := range observations {
		maps.Copy(merged, o)
	}
	return merged
}
