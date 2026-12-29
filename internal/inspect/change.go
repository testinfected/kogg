package inspect

import (
	"slices"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// revisionAnnotation is where the Deployment controller writes the revision
// of a Deployment, and of each of its ReplicaSets: the latest ReplicaSet has
// the revision of its Deployment.
const revisionAnnotation = "deployment.kubernetes.io/revision"

// PodsOfLatestChange returns the pods of the latest change of Deployment d,
// among pods: those of its latest ReplicaSet, among replicaSets. The pods of
// an older change, which a change that can't roll out keeps running, say
// nothing of why the latest one doesn't run. There are none while the
// Deployment controller hasn't seen the latest change, whose ReplicaSet may
// not exist yet, nor while its latest ReplicaSet isn't among replicaSets.
func PodsOfLatestChange(d *apps.Deployment, replicaSets []apps.ReplicaSet, pods []core.Pod) []core.Pod {
	if unseen(d) {
		return nil
	}
	latest := latestReplicaSet(d, replicaSets)
	if latest == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(pods), func(p core.Pod) bool {
		return !madeBy(p, latest)
	})
}

// latestReplicaSet returns the ReplicaSet of d, among replicaSets, at the
// revision of d, or nil when there is none, or when d has no revision to
// tell which one it is.
func latestReplicaSet(d *apps.Deployment, replicaSets []apps.ReplicaSet) *apps.ReplicaSet {
	if !revised(d) {
		return nil
	}
	i := slices.IndexFunc(replicaSets, func(rs apps.ReplicaSet) bool {
		return meta.IsControlledBy(&rs, d) && revision(&rs) == revision(d)
	})
	if i < 0 {
		return nil
	}
	return &replicaSets[i]
}

// revised tells whether the Deployment controller gave d a revision, as it
// does once it sees a Deployment, unless someone removes it.
func revised(d *apps.Deployment) bool {
	return revision(d) != ""
}

// revision returns the revision the Deployment controller gave to a
// Deployment or a ReplicaSet.
func revision(o meta.Object) string {
	return o.GetAnnotations()[revisionAnnotation]
}

// madeBy tells whether pod p was made by ReplicaSet rs: whether it has the
// hash of the pod template of rs.
func madeBy(p core.Pod, rs *apps.ReplicaSet) bool {
	return p.Labels[apps.DefaultDeploymentUniqueLabelKey] == rs.Labels[apps.DefaultDeploymentUniqueLabelKey]
}
