package apitest

import (
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a pod.
var (
	// PodName is the name of the pod.
	PodName = mint.NewAttribute[core.Pod, string]()
	// PodImage is the image of its container.
	PodImage = mint.NewAttribute[core.Pod, string]()
	// WaitingReason is why its container waits to run, such as
	// ErrImagePull. Its container runs when there is none.
	WaitingReason = mint.NewAttribute[core.Pod, string]()
)

// APod mints a pod named web-1 of one container that runs nginx, unless told
// otherwise.
var APod = mint.A(func(f *mint.Facts[core.Pod]) core.Pod {
	image := f.Get(PodImage, "nginx:1.27")
	return core.Pod{
		Name:      f.Get(PodName, "web-1"),
		Namespace: "default",
		Spec:      core.PodSpec{Containers: []core.Container{{Name: "api", Image: image}}},
		Status: core.PodStatus{ContainerStatuses: []core.ContainerStatus{{
			Name:  "api",
			Image: image,
			State: stateOf(f.Get(WaitingReason, "")),
		}}},
	}
})

// stateOf returns the state of a container that waits for that reason, or
// that runs when there is no reason.
func stateOf(reason string) core.ContainerState {
	if reason == "" {
		return core.ContainerState{Running: &core.ContainerStateRunning{}}
	}
	return core.ContainerState{Waiting: &core.ContainerStateWaiting{Reason: reason}}
}
