package apitest

import (
	apps "k8s.io/api/apps/v1"

	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a StatefulSet.
var (
	// Runs is the number of replicas the StatefulSet asks for.
	Runs = mint.NewAttribute[*apps.StatefulSet, int32]()
	// Outdated is the number of its replicas still to be replaced by one of
	// its latest template.
	Outdated = mint.NewAttribute[*apps.StatefulSet, int32]()
	// Surplus is the number of pods it still has beyond the replicas it asks
	// for, as while it scales down.
	Surplus = mint.NewAttribute[*apps.StatefulSet, int32]()
	// ReadyPods is the number of its pods that are ready, of any template.
	ReadyPods = mint.NewAttribute[*apps.StatefulSet, int32]()
	// unobserved is the number of generations its controller has yet to see.
	unobserved = mint.NewAttribute[*apps.StatefulSet, int64]()
)

// Unobserved is the state of a StatefulSet whose latest change its
// controller hasn't seen yet.
var Unobserved mint.State[*apps.StatefulSet] = func(o mint.Order[*apps.StatefulSet]) mint.Order[*apps.StatefulSet] {
	return o.ThatHas(unobserved, 1)
}

// latestGeneration is the generation of the spec of a StatefulSet: it was
// changed once.
const latestGeneration = 2

// AStatefulSet mints a StatefulSet named db that has rolled out: its
// controller saw its latest generation, and every replica it asks for is
// updated and ready, unless told otherwise.
var AStatefulSet = mint.A(func(f *mint.Facts[*apps.StatefulSet]) *apps.StatefulSet {
	want := f.Get(Runs, 1)
	pods := want + f.Get(Surplus, 0)
	return &apps.StatefulSet{
		Name:       "db",
		Namespace:  "default",
		Generation: latestGeneration,
		Spec:       apps.StatefulSetSpec{Replicas: new(want)},
		Status: apps.StatefulSetStatus{
			ObservedGeneration: latestGeneration - f.Get(unobserved, 0),
			Replicas:           pods,
			UpdatedReplicas:    pods - f.Get(Outdated, 0),
			ReadyReplicas:      f.Get(ReadyPods, pods),
		},
	}
})
