package inspect

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	core "k8s.io/api/core/v1"
)

// causeOf says why the pods don't run: the cause of the first pod that has
// one, or none.
func causeOf(pods []core.Pod) string {
	for _, p := range pods {
		if cause := podCause(p); cause != "" {
			return cause
		}
	}
	return ""
}

// podCause says why the pod doesn't run: that no node can run it, or else the
// cause of its first container that waits for something wrong, or none.
func podCause(p core.Pod) string {
	if cause := schedulingCause(p.Status); cause != "" {
		return cause
	}
	for _, status := range p.Status.ContainerStatuses {
		if cause := waitingCause(status); cause != "" {
			return cause
		}
	}
	return ""
}

// schedulingCause says that no node can run the pod, in the scheduler's
// words without its advice on preemption, or gives no cause when the pod is
// scheduled or waits to be.
func schedulingCause(status core.PodStatus) string {
	cause := withoutPreemptionAdvice(schedulerMessage(status))
	if cause == "" {
		return ""
	}
	return fmt.Sprintf("pods can't be scheduled: %s", cause)
}

// withoutPreemptionAdvice returns what the scheduler says up to its advice
// on preemption, which depends on the cluster rather than on the cause.
func withoutPreemptionAdvice(message string) string {
	kept, _, _ := strings.Cut(message, " preemption: ")
	return kept
}

// schedulerMessage returns what the scheduler says of why no node can run
// the pod, or nothing when it hasn't said so.
func schedulerMessage(status core.PodStatus) string {
	found := slices.IndexFunc(status.Conditions, unschedulable)
	if found < 0 {
		return ""
	}
	return status.Conditions[found].Message
}

// unschedulable tells whether the condition says that no node can run the
// pod.
func unschedulable(condition core.PodCondition) bool {
	return condition.Type == core.PodScheduled && condition.Reason == core.PodReasonUnschedulable
}

// waitingCause says why the container waits to run, when it waits for
// something wrong, or gives no cause.
func waitingCause(status core.ContainerStatus) string {
	waiting := status.State.Waiting
	if waiting == nil {
		return ""
	}
	if cantPullImage(waiting.Reason) {
		return imagePullFailure(status.Image)
	}
	if misconfigured(waiting.Reason) {
		return misconfigurationFailure(waiting.Message)
	}
	return ""
}

// cantPullImage tells whether a container that waits for that reason does
// so because its image can't be pulled.
func cantPullImage(reason string) bool {
	return slices.Contains(imagePullFailures, reason)
}

// imagePullFailure says that the image can't be pulled.
func imagePullFailure(image string) string {
	return fmt.Sprintf("image \"%s\" can't be pulled", image)
}

// imagePullFailures are the reasons a container waits for when its image
// can't be pulled: the first failure, the wait before the next try, and a
// name that isn't an image's.
var imagePullFailures = []string{"ErrImagePull", "ImagePullBackOff", "InvalidImageName"}

// misconfigured tells whether a container that waits for that reason does so
// because its settings can't be given to it, such as a missing Secret.
func misconfigured(reason string) bool {
	return reason == "CreateContainerConfigError"
}

// misconfigurationFailure says what settings a container misses, in Kogg's
// words when a rewrite recognises the kubelet's message, or as the kubelet
// says it.
func misconfigurationFailure(message string) string {
	return missingSettings.rewrite(message)
}

// missingSettings rewrite what the kubelet says when a Secret, a ConfigMap
// or one of their keys that a container takes values from doesn't exist.
var missingSettings = rewrites{
	{regexp.MustCompile(`^secret "([^"]+)" not found$`), `Secret "${1}" not found`},
	{regexp.MustCompile(`^configmap "([^"]+)" not found$`), `ConfigMap "${1}" not found`},
	{regexp.MustCompile(`^couldn't find key (\S+) in (Secret|ConfigMap) [^/]+/(.+)$`), `key "${1}" not found in ${2} "${3}"`},
}
