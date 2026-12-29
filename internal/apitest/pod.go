package apitest

import (
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a pod.
var (
	// PodName is the name of the pod.
	PodName = mint.NewAttribute[core.Pod, string]()
	// Containers are the containers of the pod, such as
	// mint.AListOf(AContainer).
	Containers = mint.NewAttribute[core.Pod, mint.Order[[]Container]]()
	// Unschedulable is what the scheduler says of why no node can run the
	// pod, such as `0/1 nodes are available: 1 Insufficient memory.`. The
	// pod is scheduled when there is none.
	Unschedulable = mint.NewAttribute[core.Pod, string]()
)

// APod mints a pod named web-1 of one container as AContainer mints it,
// unless told otherwise.
var APod = mint.A(func(f *mint.Facts[core.Pod]) core.Pod {
	containers := f.Mint(Containers, mint.AListOf(AContainer))
	return core.Pod{
		Name:      f.Get(PodName, "web-1"),
		Namespace: "default",
		Spec:      core.PodSpec{Containers: specsOf(containers)},
		Status: core.PodStatus{
			Conditions:        scheduling(f.Get(Unschedulable, "")),
			ContainerStatuses: statusesOf(containers),
		},
	}
})

// scheduling returns the condition of a pod that no node can run, for the
// reason the scheduler gives, or of a pod scheduled when there is none.
func scheduling(unschedulable string) []core.PodCondition {
	if unschedulable == "" {
		return []core.PodCondition{{Type: core.PodScheduled, Status: core.ConditionTrue}}
	}
	return []core.PodCondition{{
		Type:    core.PodScheduled,
		Status:  core.ConditionFalse,
		Reason:  core.PodReasonUnschedulable,
		Message: unschedulable,
	}}
}

// specsOf returns what the containers ask for, in their order.
func specsOf(containers []Container) []core.Container {
	specs := make([]core.Container, 0, len(containers))
	for _, c := range containers {
		specs = append(specs, c.Spec)
	}
	return specs
}

// statusesOf returns what the kubelet reports of the containers, in their
// order.
func statusesOf(containers []Container) []core.ContainerStatus {
	statuses := make([]core.ContainerStatus, 0, len(containers))
	for _, c := range containers {
		statuses = append(statuses, c.Status)
	}
	return statuses
}

// Container is a container of a pod as a test sees it: what the pod asks
// for, and what the kubelet reports of it, which Kubernetes keeps apart in
// the spec and the status of the pod, matched by name.
type Container struct {
	Spec   core.Container
	Status core.ContainerStatus
}

// What a test can say about a container.
var (
	// ContainerImage is the image of the container.
	ContainerImage = mint.NewAttribute[Container, string]()
	// WaitingReason is why the container waits to run, such as
	// ErrImagePull. It runs when there is none.
	WaitingReason = mint.NewAttribute[Container, string]()
	// WaitingMessage is what the kubelet says of why the container waits,
	// such as `secret "database" not found`. There is none by default.
	WaitingMessage = mint.NewAttribute[Container, string]()
)

// AContainer mints a container named web that runs nginx, unless told
// otherwise. Its spec and its status have the same name and image.
var AContainer = mint.A(func(f *mint.Facts[Container]) Container {
	image := f.Get(ContainerImage, "nginx:1.27")
	return Container{
		Spec: core.Container{Name: "web", Image: image},
		Status: core.ContainerStatus{
			Name:  "web",
			Image: image,
			State: stateOf(f.Get(WaitingReason, ""), f.Get(WaitingMessage, "")),
		},
	}
})

// stateOf returns the state of a container that waits for that reason, with
// the kubelet's message, or that runs when there is no reason.
func stateOf(reason, message string) core.ContainerState {
	if reason == "" {
		return core.ContainerState{Running: &core.ContainerStateRunning{}}
	}
	return core.ContainerState{Waiting: &core.ContainerStateWaiting{
		Reason:  reason,
		Message: message,
	}}
}
