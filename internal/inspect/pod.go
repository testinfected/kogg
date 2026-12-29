package inspect

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	core "k8s.io/api/core/v1"
)

// cause is why pods don't run, in Kogg's words, with its rank: the lower,
// the further the pods are from running. Its zero value is no cause.
type cause struct {
	rank rank
	says string
}

// rank is the place of a cause in the order of the causes, from the one
// furthest from running.
type rank int

// The ranks of the causes of pods, in their order.
const (
	schedulingRank rank = iota
	imagePullRank
	settingsRank
	startRank
	memoryRank
	exitRank
	readinessRank
)

// found tells whether there is a cause.
func (c cause) found() bool {
	return c.says != ""
}

// byRank orders causes by their rank.
func byRank(a, b cause) int {
	return cmp.Compare(a.rank, b.rank)
}

// causeOf says why the pods don't run: the earliest of their causes, that of
// the first pod by name among equals, so that it doesn't change with the
// order of pods, or none.
func causeOf(pods []core.Pod) string {
	causes := causesOf(slices.SortedFunc(slices.Values(pods), byName))
	if len(causes) == 0 {
		return ""
	}
	return slices.MinFunc(causes, byRank).says
}

// byName orders pods by their name.
func byName(a, b core.Pod) int {
	return strings.Compare(a.Name, b.Name)
}

// causesOf returns the causes of each pod, in the order of pods.
func causesOf(pods []core.Pod) []cause {
	var causes []cause
	for _, p := range pods {
		causes = append(causes, podCauses(p)...)
	}
	return causes
}

// podCauses returns why the pod doesn't run: that no node can run it, and
// the cause of each container that has one.
func podCauses(p core.Pod) []cause {
	causes := []cause{schedulingCause(p.Status)}
	for _, status := range p.Status.ContainerStatuses {
		causes = append(causes, containerCause(status))
	}
	return slices.DeleteFunc(causes, func(c cause) bool { return !c.found() })
}

// containerCause says why the container doesn't run as it should: what it
// waits for, or that it runs without being ready, or why it ended, or gives
// no cause.
func containerCause(status core.ContainerStatus) cause {
	if c := waitingCause(status); c.found() {
		return c
	}
	if c := runningCause(status); c.found() {
		return c
	}
	return endedCause(status)
}

// endedCause says why the container ended, and that it is restarted, or
// gives no cause when it hasn't ended.
func endedCause(status core.ContainerStatus) cause {
	ended := endOf(status)
	if ended == nil {
		return cause{}
	}
	if failedToStart(ended) {
		return cause{startRank, startFailure(ended.Message)}
	}
	if outOfMemory(ended) {
		return cause{memoryRank, "the container goes over its memory limit, and is restarted"}
	}
	return cause{exitRank, fmt.Sprintf("the container exits with code %d, and is restarted", ended.ExitCode)}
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
func runningCause(status core.ContainerStatus) cause {
	if failsReadiness(status) {
		return cause{readinessRank, "its readiness probe fails"}
	}
	return cause{}
}

// failsReadiness tells whether the container runs without being ready.
func failsReadiness(status core.ContainerStatus) bool {
	return status.State.Running != nil && !status.Ready
}

// schedulingCause says that no node can run the pod, in the scheduler's
// words without its advice on preemption, or gives no cause when the pod is
// scheduled or waits to be.
func schedulingCause(status core.PodStatus) cause {
	said := withoutPreemptionAdvice(schedulerMessage(status))
	if said == "" {
		return cause{}
	}
	return cause{schedulingRank, fmt.Sprintf("pods can't be scheduled: %s", said)}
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
func waitingCause(status core.ContainerStatus) cause {
	waiting := status.State.Waiting
	if waiting == nil {
		return cause{}
	}
	if cantPullImage(waiting.Reason) {
		return cause{imagePullRank, imagePullFailure(status.Image, waiting.Message)}
	}
	if misconfigured(waiting.Reason) {
		return cause{settingsRank, misconfigurationFailure(waiting.Message)}
	}
	if cantStart(waiting.Reason) {
		return cause{startRank, startFailure(waiting.Message)}
	}
	return cause{}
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
