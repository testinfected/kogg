package inspect

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// JudgedFrom returns an empty object of each kind that a resource of the same
// kind as kind is judged from, besides itself: those it is directly judged
// from, each followed by those that one is judged from in turn.
func JudgedFrom(kind client.Object) []client.Object {
	var kinds []client.Object
	for _, direct := range directlyJudgedFrom(kind) {
		kinds = append(kinds, direct)
		kinds = append(kinds, JudgedFrom(direct)...)
	}
	return kinds
}

// directlyJudgedFrom returns an empty object of each kind that a resource of
// the same kind as kind leads to, without going through another. They aren't
// all those Kubernetes makes for it, only those Kogg reads.
func directlyJudgedFrom(kind client.Object) []client.Object {
	switch kind.(type) {
	case *apps.Deployment:
		// They tell which pods are of its latest change
		return []client.Object{&apps.ReplicaSet{}}
	case *apps.ReplicaSet:
		// They tell why it isn't ready
		return []client.Object{&core.Pod{}}
	default:
		return nil
	}
}
