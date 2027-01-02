package inspect

import (
	"fmt"
	"regexp"
	"slices"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Deployment inspects the Deployment as the API server stored it, with the
// pods of its latest change. It is ready when it runs what was last applied:
// every desired replica is updated and available, zero included. Its
// observations are its replicas.
func Deployment(d *apps.Deployment, pods ...core.Pod) Inspection {
	ready, desired := readyReplicasOfDeployment(d), desiredReplicasOfDeployment(d)
	inspection := Inspection{
		Ready:        rolledOut(d) && allAvailable(d),
		Observations: map[string]string{"replicas": replicas(ready, desired)},
	}
	if !inspection.Ready {
		cause := creationCause(d.Status)
		if cause == "" {
			cause = causeOf(pods)
		}
		inspection.Message = withCause(replicasReady(ready, desired), cause)
	}
	return inspection
}

// refusedPods rewrite what the API server says when it refuses the pods of a
// Deployment, without the name of the pod, which changes on each try.
var refusedPods = rewrites{
	{said: regexp.MustCompile(`^pods "[^"]+" is forbidden: (.+)$`), says: `${1}`},
}

// creationCause says that the Deployment's pods can't be created, and why,
// or gives no cause when they can.
func creationCause(status apps.DeploymentStatus) string {
	message := refusal(status)
	if message == "" {
		return ""
	}
	return fmt.Sprintf("pods can't be created: %s", refusedPods.rewrite(message))
}

// refusal returns what the API server said when it refused the Deployment's
// pods, or nothing when it hasn't refused them.
func refusal(status apps.DeploymentStatus) string {
	found := slices.IndexFunc(status.Conditions, cantCreatePods)
	if found < 0 {
		return ""
	}
	return status.Conditions[found].Message
}

// cantCreatePods tells whether the condition says that the Deployment's pods
// can't be created.
func cantCreatePods(condition apps.DeploymentCondition) bool {
	return condition.Type == apps.DeploymentReplicaFailure && condition.Status == core.ConditionTrue
}

// RolloutOfDeployment returns the rollout of the Deployment, as its status
// tells.
func RolloutOfDeployment(d *apps.Deployment) Rollout {
	return Rollout{
		Updated: updatedReplicasOfDeployment(d),
		Desired: desiredReplicasOfDeployment(d),
		Old:     oldReplicas(d),
		Unseen:  unseenDeployment(d),
	}
}

// updatedReplicasOfDeployment counts the pods of the Deployment that run its
// latest template.
func updatedReplicasOfDeployment(d *apps.Deployment) int32 {
	return d.Status.UpdatedReplicas
}

// desiredReplicasOfDeployment returns the replicas the Deployment asks for.
func desiredReplicasOfDeployment(d *apps.Deployment) int32 {
	return desiredReplicas(d.Spec.Replicas)
}

// unseenDeployment tells whether the Deployment controller has yet to see the
// latest generation of the Deployment.
func unseenDeployment(d *apps.Deployment) bool {
	return unseen(d, d.Status.ObservedGeneration)
}

// readyReplicasOfDeployment counts the available replicas of the Deployment
// that run its latest template. Its status counts the available pods of every
// template, so those of an older one are taken off, never below zero: exact
// while they are available, as a rolling update keeps them.
func readyReplicasOfDeployment(d *apps.Deployment) int32 {
	return max(availableReplicas(d)-oldReplicas(d), 0)
}

// availableReplicas counts the available pods of the Deployment, of any
// template.
func availableReplicas(d *apps.Deployment) int32 {
	return d.Status.AvailableReplicas
}

// oldReplicas counts the pods of the Deployment left of an older template.
func oldReplicas(d *apps.Deployment) int32 {
	return totalReplicasOfDeployment(d) - updatedReplicasOfDeployment(d)
}

// totalReplicasOfDeployment counts the pods of the Deployment, of any
// template, available or not.
func totalReplicasOfDeployment(d *apps.Deployment) int32 {
	return d.Status.Replicas
}

// rolledOut tells whether the rollout of the Deployment is done.
func rolledOut(d *apps.Deployment) bool {
	return RolloutOfDeployment(d).Done()
}

// allAvailable tells whether every desired replica of the Deployment is
// available.
func allAvailable(d *apps.Deployment) bool {
	return availableReplicas(d) == desiredReplicasOfDeployment(d)
}

// revisionAnnotation is where the Deployment controller writes the revision
// of a Deployment, and of each of its ReplicaSets: the latest ReplicaSet has
// the revision of its Deployment.
const revisionAnnotation = "deployment.kubernetes.io/revision"

// PodsOfLatestDeploymentChange returns the pods of the latest change of
// Deployment d, among pods: those of its latest ReplicaSet, among
// replicaSets. The pods of an older change, which a change that can't roll
// out keeps running, say nothing of why the latest one doesn't run. There are
// none while the Deployment controller hasn't seen the latest change, whose
// ReplicaSet may not exist yet, nor while its latest ReplicaSet isn't among
// replicaSets.
func PodsOfLatestDeploymentChange(d *apps.Deployment, replicaSets []apps.ReplicaSet, pods []core.Pod) []core.Pod {
	if unseenDeployment(d) {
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
