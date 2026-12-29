package apitest

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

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
	// Revision is the revision its controller gave to the latest change of
	// the Deployment, "2" by default: it was changed once.
	Revision = mint.NewAttribute[*apps.Deployment, string]()
	// generation is the generation of the Deployment's spec.
	generation = mint.NewAttribute[*apps.Deployment, int64]()
	// observedGeneration is the generation its controller last saw.
	observedGeneration = mint.NewAttribute[*apps.Deployment, int64]()
	// uid is the UID the API server gave the Deployment.
	uid = mint.NewAttribute[*apps.Deployment, types.UID]()
)

// Unseen is the state of a Deployment whose latest change its controller
// hasn't seen yet.
var Unseen mint.State[*apps.Deployment] = func(o mint.Order[*apps.Deployment]) mint.Order[*apps.Deployment] {
	return o.ThatHas(generation, 2).AndHas(observedGeneration, 1)
}

// Recreated is the state of a Deployment deleted and created again under
// the same name: it has a UID of its own, and the ReplicaSets left of the
// one before aren't its own.
var Recreated mint.State[*apps.Deployment] = func(o mint.Order[*apps.Deployment]) mint.Order[*apps.Deployment] {
	return o.ThatHas(uid, "web-uid-2")
}

// Unrevised is the state of a Deployment whose controller saw its latest
// generation, yet that has no revision, such as one whose annotation was
// removed by hand.
var Unrevised mint.State[*apps.Deployment] = func(o mint.Order[*apps.Deployment]) mint.Order[*apps.Deployment] {
	return o.ThatHas(Revision, "")
}

// revisionAnnotation is where the Deployment controller writes the revision
// of a Deployment and of each of its ReplicaSets.
const revisionAnnotation = "deployment.kubernetes.io/revision"

// ADeployment mints a Deployment named web that has rolled out: its
// controller saw its latest generation, at revision 2, and every replica it
// wants is updated and available, unless told otherwise.
var ADeployment = mint.A(func(f *mint.Facts[*apps.Deployment]) *apps.Deployment {
	want := f.Get(Wants, 1)
	latest := f.Get(generation, 1)
	return &apps.Deployment{
		Name:        "web",
		Namespace:   "default",
		UID:         f.Get(uid, "web-uid"),
		Annotations: revisionAnnotations(f.Get(Revision, "2")),
		Generation:  latest,
		Spec:        apps.DeploymentSpec{Replicas: new(want)},
		Status: apps.DeploymentStatus{
			ObservedGeneration: f.Get(observedGeneration, latest),
			Replicas:           want + f.Get(OldPods, 0),
			UpdatedReplicas:    want,
			AvailableReplicas:  f.Get(Available, want),
			Conditions:         creation(f.Get(ReplicaFailure, "")),
		},
	}
})

// revisionAnnotations returns the annotation of a Deployment or a
// ReplicaSet at revision, or none when there is no revision.
func revisionAnnotations(revision string) map[string]string {
	if revision == "" {
		return nil
	}
	return map[string]string{revisionAnnotation: revision}
}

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
