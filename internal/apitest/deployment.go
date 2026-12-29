package apitest

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a Deployment.
var (
	// Wants is the number of replicas the Deployment asks for.
	Wants = mint.NewAttribute[*apps.Deployment, int32]()
	// Available is the number of its replicas that are available.
	Available = mint.NewAttribute[*apps.Deployment, int32]()
	// OldPods is the number of pods left of an older template.
	OldPods = mint.NewAttribute[*apps.Deployment, int32]()
	// ReplicaFailure is what the API server says of why the Deployment's pods
	// can't be created, such as a quota that refuses them. They can when
	// there is none.
	ReplicaFailure = mint.NewAttribute[*apps.Deployment, string]()
	// generation is the generation of the Deployment's spec.
	generation = mint.NewAttribute[*apps.Deployment, int64]()
	// observedGeneration is the generation its controller last saw.
	observedGeneration = mint.NewAttribute[*apps.Deployment, int64]()
)

// Unseen is the state of a Deployment whose latest change its controller
// hasn't seen yet.
var Unseen mint.State[*apps.Deployment] = func(o mint.Order[*apps.Deployment]) mint.Order[*apps.Deployment] {
	return o.ThatHas(generation, 2).AndHas(observedGeneration, 1)
}

// ADeployment mints a Deployment that has rolled out: its controller saw its
// latest generation, and every replica it wants is updated and available,
// unless told otherwise.
var ADeployment = mint.A(func(f *mint.Facts[*apps.Deployment]) *apps.Deployment {
	want := f.Get(Wants, 1)
	latest := f.Get(generation, 1)
	return &apps.Deployment{
		Namespace:  "default",
		Generation: latest,
		Spec:       apps.DeploymentSpec{Replicas: new(want)},
		Status: apps.DeploymentStatus{
			ObservedGeneration: f.Get(observedGeneration, latest),
			Replicas:           want + f.Get(OldPods, 0),
			UpdatedReplicas:    want,
			AvailableReplicas:  f.Get(Available, want),
			Conditions:         creation(f.Get(ReplicaFailure, "")),
		},
	}
})

// creation returns the condition of a Deployment whose pods can't be
// created, for the reason the API server gives, or none when there is no
// reason.
func creation(failure string) []apps.DeploymentCondition {
	if failure == "" {
		return nil
	}
	return []apps.DeploymentCondition{{
		Type:    apps.DeploymentReplicaFailure,
		Status:  core.ConditionTrue,
		Reason:  "FailedCreate",
		Message: failure,
	}}
}
