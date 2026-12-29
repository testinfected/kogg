package inspect

import (
	"fmt"
	"regexp"
	"slices"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
)

// Deployment inspects the Deployment as the API server stored it, with the
// pods of its latest change. It is ready when it runs what was last applied:
// every desired replica is updated and available, zero included. Its
// observations are its replicas.
func Deployment(d *apps.Deployment, pods ...core.Pod) Inspection {
	inspection := Inspection{
		Ready:        rolledOut(d) && allAvailable(d),
		Observations: map[string]string{"replicas": replicas(d)},
	}
	if !inspection.Ready {
		cause := creationCause(d.Status)
		if cause == "" {
			cause = causeOf(pods)
		}
		inspection.Message = withCause(replicasReady(d), cause)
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

// withCause ends the message with the cause, if there is one.
func withCause(message, cause string) string {
	if cause == "" {
		return message
	}
	return message + ": " + cause
}

// replicas shows the replicas of the Deployment as ready over desired.
func replicas(d *apps.Deployment) string {
	return fmt.Sprintf("%d/%d", readyReplicas(d), desiredReplicas(d))
}

// replicasReady says how many of the desired replicas of the Deployment are
// ready.
func replicasReady(d *apps.Deployment) string {
	return fmt.Sprintf("%d of %d replicas ready", readyReplicas(d), desiredReplicas(d))
}

// readyReplicas counts the available replicas of the Deployment that run its
// latest template. Its status counts the available pods of every template,
// so those of an older one are taken off, never below zero: exact while
// they are available, as a rolling update keeps them.
func readyReplicas(d *apps.Deployment) int32 {
	return max(d.Status.AvailableReplicas-oldReplicas(d), 0)
}

// oldReplicas counts the pods of the Deployment left of an older template.
func oldReplicas(d *apps.Deployment) int32 {
	return d.Status.Replicas - d.Status.UpdatedReplicas
}

// rolledOut tells whether the rollout of the Deployment is done.
func rolledOut(d *apps.Deployment) bool {
	return RolloutOf(d).Done()
}

// allAvailable tells whether every desired replica of the Deployment is
// available.
func allAvailable(d *apps.Deployment) bool {
	return d.Status.AvailableReplicas == desiredReplicas(d)
}

// desiredReplicas returns the replicas the Deployment asks for, one when
// left out, as Kubernetes defaults it.
func desiredReplicas(d *apps.Deployment) int32 {
	if d.Spec.Replicas == nil {
		return 1
	}
	return *d.Spec.Replicas
}
