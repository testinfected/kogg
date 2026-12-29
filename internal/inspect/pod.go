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
// cause of its first container that has one, or none.
func podCause(p core.Pod) string {
	if cause := schedulingCause(p.Status); cause != "" {
		return cause
	}
	for _, status := range p.Status.ContainerStatuses {
		if cause := containerCause(status); cause != "" {
			return cause
		}
	}
	return ""
}

// containerCause says why the container doesn't run as it should: what it
// waits for, or that it runs without being ready, or why it ended, or gives
// no cause.
func containerCause(status core.ContainerStatus) string {
	if cause := waitingCause(status); cause != "" {
		return cause
	}
	if cause := runningCause(status); cause != "" {
		return cause
	}
	return endedCause(status)
}

// endedCause says why the container ended, and that it is restarted, or
// gives no cause when it hasn't ended.
func endedCause(status core.ContainerStatus) string {
	ended := endOf(status)
	if ended == nil {
		return ""
	}
	if failedToStart(ended) {
		return startFailure(ended.Message)
	}
	if outOfMemory(ended) {
		return "the container goes over its memory limit, and is restarted"
	}
	return fmt.Sprintf("the container exits with code %d, and is restarted", ended.ExitCode)
}

// endOf returns how the container ended: its state, as Kubernetes 1.37 shows
// it until the container is restarted, or its last state while it backs off,
// as older versions show it. Never the last state of a container that runs
// again: that end is over, and the container may have recovered since.
func endOf(status core.ContainerStatus) *core.ContainerStateTerminated {
	if status.State.Terminated != nil {
		return status.State.Terminated
	}
	if backingOff(status) {
		return status.LastTerminationState.Terminated
	}
	return nil
}

// backingOff tells whether the container waits to be restarted after it
// ended.
func backingOff(status core.ContainerStatus) bool {
	return status.State.Waiting != nil && status.State.Waiting.Reason == "CrashLoopBackOff"
}

// failedToStart tells whether the container ended because the runtime
// couldn't start its process, rather than after it ran.
func failedToStart(ended *core.ContainerStateTerminated) bool {
	return ended.Reason == "StartError"
}

// outOfMemory tells whether the container ended because it went over its
// memory limit, rather than by exiting.
func outOfMemory(ended *core.ContainerStateTerminated) bool {
	return ended.Reason == "OOMKilled"
}

// runningCause says that the container runs but its readiness probe fails,
// or gives no cause.
func runningCause(status core.ContainerStatus) string {
	if failsReadiness(status) {
		return "its readiness probe fails"
	}
	return ""
}

// failsReadiness tells whether the container runs without being ready.
func failsReadiness(status core.ContainerStatus) bool {
	return status.State.Running != nil && !status.Ready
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
		return imagePullFailure(status.Image, waiting.Message)
	}
	if misconfigured(waiting.Reason) {
		return misconfigurationFailure(waiting.Message)
	}
	if cantStart(waiting.Reason) {
		return startFailure(waiting.Message)
	}
	return ""
}

// cantPullImage tells whether a container that waits for that reason does
// so because its image can't be pulled.
func cantPullImage(reason string) bool {
	return slices.Contains(imagePullFailures, reason)
}

// imagePullFailure says that the image can't be pulled, and why when a
// rewrite recognises what the kubelet says of it.
func imagePullFailure(image, message string) string {
	return fmt.Sprintf("image \"%s\" can't be pulled", image) + pullFailureReason(message)
}

// pullFailureReason says why an image can't be pulled, in Kogg's words, or
// nothing when no rewrite recognises the message: the kubelet's message
// names addresses of its own, too long to quote.
func pullFailureReason(message string) string {
	if says, recognised := failedPulls.recognise(message); recognised {
		return ": " + says
	}
	return ""
}

// failedPulls rewrite what the kubelet says, through containerd, when it
// can't pull an image. A registry answers alike for an image that doesn't
// exist and one it refuses, so as not to tell which private images exist.
var failedPulls = rewrites{
	{regexp.MustCompile(`: not found$`), "not found"},
	{regexp.MustCompile(`no such host|connection refused|i/o timeout`), "registry unreachable"},
	{regexp.MustCompile(`401 Unauthorized|403 Forbidden|pull access denied`), "not found, or access refused"},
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

// cantStart tells whether a container that waits for that reason does so
// because the runtime can't create or start it, such as for a command that
// doesn't exist.
func cantStart(reason string) bool {
	return slices.Contains(startFailures, reason)
}

// startFailure says that the container can't start, with what the runtime
// says of why, without its layers when a rewrite recognises it, or as the
// runtime says it.
func startFailure(message string) string {
	return "the container can't start: " + failedStarts.rewrite(message)
}

// startFailures are the reasons a container waits for when the runtime can't
// create it or start it.
var startFailures = []string{"CreateContainerError", "RunContainerError"}

// failedStarts rewrite what the runtime says when it can't start a
// container, from the error of the container's own process on, without the
// runtime's layers that pass it along.
var failedStarts = rewrites{
	{regexp.MustCompile(`^.*?(error during container init: .+)$`), `${1}`},
}
