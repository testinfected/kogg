package apitest

import (
	"fmt"
	"strconv"

	apps "k8s.io/api/apps/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a ReplicaSet, through its states.
var (
	// owner is the Deployment that controls the ReplicaSet.
	owner = mint.NewAttribute[apps.ReplicaSet, mint.Order[*apps.Deployment]]()
	// behind is how many revisions the change the ReplicaSet runs is behind
	// the latest change of its owner.
	behind = mint.NewAttribute[apps.ReplicaSet, int]()
	// hash is the hash of the pod template the ReplicaSet runs, which it
	// gives its pods as the label pod-template-hash.
	hash = mint.NewAttribute[apps.ReplicaSet, string]()
)

// The hashes of the pod templates of the latest change of a Deployment, and
// of the one before.
const (
	latestHash = "latest"
	olderHash  = "old"
)

// OwnedBy is the state of a ReplicaSet controlled by the Deployment of
// order d, such as mint.TheSame(deployment) for one the test minted. Unlike
// most states, it takes what it relates the ReplicaSet to.
func OwnedBy(d mint.Order[*apps.Deployment]) mint.State[apps.ReplicaSet] {
	return func(o mint.Order[apps.ReplicaSet]) mint.Order[apps.ReplicaSet] {
		return o.ThatHas(owner, d)
	}
}

// Superseded is the state of a ReplicaSet of an older change of its
// Deployment, which a change that can't roll out keeps running: its
// revision is one behind the Deployment's, and its pod template has a hash
// of its own.
var Superseded mint.State[apps.ReplicaSet] = func(o mint.Order[apps.ReplicaSet]) mint.Order[apps.ReplicaSet] {
	return o.ThatHas(behind, 1).AndHas(hash, olderHash)
}

// AReplicaSet mints the ReplicaSet of the latest change of a Deployment
// ADeployment mints, controlled by it and at its revision, unless told
// otherwise.
var AReplicaSet = mint.A(func(f *mint.Facts[apps.ReplicaSet]) apps.ReplicaSet {
	d := f.Mint(owner, ADeployment)
	template := f.Get(hash, latestHash)
	return apps.ReplicaSet{
		Name:            d.Name + "-" + template,
		Namespace:       d.Namespace,
		Labels:          templateLabels(template),
		Annotations:     revisionAnnotations(revisionBehind(d, f.Get(behind, 0))),
		OwnerReferences: []meta.OwnerReference{*meta.NewControllerRef(d, apps.SchemeGroupVersion.WithKind("Deployment"))},
	}
})

// revisionBehind returns the revision n behind the latest of Deployment d,
// or none when d has none. A revision that isn't a number is a mistake in
// the test: it panics.
func revisionBehind(d *apps.Deployment, n int) string {
	revision, revised := d.Annotations[revisionAnnotation]
	if !revised {
		return ""
	}
	latest, err := strconv.Atoi(revision)
	if err != nil {
		panic(fmt.Errorf("revision of the Deployment %s isn't a number: %w", d.Name, err))
	}
	return strconv.Itoa(latest - n)
}
