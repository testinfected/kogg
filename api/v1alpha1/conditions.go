package v1alpha1

// The conditions of an Application, as tools built on kstatus read them
// (ADR-0016).
const (
	// ReadyCondition is true when every component of the Application is
	// ready. It is always present.
	ReadyCondition = "Ready"
	// ReconcilingCondition is true while the Application moves towards its
	// latest generation, and absent otherwise.
	ReconcilingCondition = "Reconciling"
)

// The reasons of the Ready condition.
const (
	// ComponentsReadyReason says that every component is ready.
	ComponentsReadyReason = "ComponentsReady"
	// ComponentsNotReadyReason says that some components are not ready.
	ComponentsNotReadyReason = "ComponentsNotReady"
)

// The reasons of the Reconciling condition.
const (
	// ProgressingReason says that a component is rolling out.
	ProgressingReason = "Progressing"
	// ApplyFailedReason says that the resources of a component failed to
	// apply.
	ApplyFailedReason = "ApplyFailed"
)
