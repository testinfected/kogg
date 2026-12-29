package apitest

import (
	apps "k8s.io/api/apps/v1"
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
	// TemplateHash is the hash of the pod template the pod was made from,
	// which its ReplicaSet gives it as the label pod-template-hash: it tells
	// the change of the Deployment the pod belongs to. It takes the place of
	// the hash of the ReplicaSet the pod is MadeBy, for a ReplicaSet a test
	// makes itself.
	TemplateHash = mint.NewAttribute[core.Pod, string]()
	// madeBy is the ReplicaSet that made the pod.
	madeBy = mint.NewAttribute[core.Pod, mint.Order[apps.ReplicaSet]]()
)

// MadeBy is the state of a pod made by the ReplicaSet of order rs, such as
// mint.TheSame(replicaSet) for one the test minted: the pod has the hash of
// its pod template. Unlike most states, it takes what it relates the pod
// to.
func MadeBy(rs mint.Order[apps.ReplicaSet]) mint.State[core.Pod] {
	return func(o mint.Order[core.Pod]) mint.Order[core.Pod] {
		return o.ThatHas(madeBy, rs)
	}
}

// OfAnOlderChange is the state of a pod of an older change of its
// Deployment, made by a ReplicaSet that is Superseded.
var OfAnOlderChange mint.State[core.Pod] = func(o mint.Order[core.Pod]) mint.Order[core.Pod] {
	return o.ThatIs(MadeBy(AReplicaSet.ThatIs(Superseded)))
}

// APod mints a pod named web-1 made by the ReplicaSet AReplicaSet mints, of
// the latest change of its Deployment, of one container as AContainer mints
// it, unless told otherwise.
var APod = mint.A(func(f *mint.Facts[core.Pod]) core.Pod {
	containers := f.Mint(Containers, mint.AListOf(AContainer))
	return core.Pod{
		Name:      f.Get(PodName, "web-1"),
		Namespace: "default",
		Labels:    templateLabels(templateHashOf(f)),
		Spec:      core.PodSpec{Containers: specsOf(containers)},
		Status: core.PodStatus{
			Conditions:        scheduling(f.Get(Unschedulable, "")),
			ContainerStatuses: statusesOf(containers),
		},
	}
})

// templateHashOf returns the hash of the pod template of the pod of facts
// f: the one the test gave, or else that of the ReplicaSet that made it,
// AReplicaSet by default.
func templateHashOf(f *mint.Facts[core.Pod]) string {
	if f.Given(TemplateHash) {
		return f.Get(TemplateHash, "")
	}
	return f.Mint(madeBy, AReplicaSet).Labels[apps.DefaultDeploymentUniqueLabelKey]
}

// templateLabels returns the label of a pod made from the template of
// hash, which its ReplicaSet has too.
func templateLabels(hash string) map[string]string {
	return map[string]string{apps.DefaultDeploymentUniqueLabelKey: hash}
}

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
	// EndReason is why the container ended, such as Error or OOMKilled. Its
	// state is then terminated, as Kubernetes 1.37 shows it until it is
	// restarted. It hasn't ended when there is none.
	EndReason = mint.NewAttribute[Container, string]()
	// ExitCode is the code the container ended with, 0 by default.
	ExitCode = mint.NewAttribute[Container, int32]()
	// EndMessage is what the kubelet says of why the container ended, such
	// as the runtime's error for StartError. There is none by default.
	EndMessage = mint.NewAttribute[Container, string]()
	// Restarts is how many times the kubelet restarted the container, 0 by
	// default.
	Restarts = mint.NewAttribute[Container, int32]()
	// ready is whether the container passes its readiness probe.
	ready = mint.NewAttribute[Container, bool]()
	// endShown is where the status shows the end of the container.
	endShown = mint.NewAttribute[Container, place]()
)

// place is where the status shows the end of a container.
type place int

const (
	// inState is in its state, as Kubernetes 1.37 shows it until it is
	// restarted.
	inState place = iota
	// inLastStateWhileBackingOff is in its last state, while it waits with
	// CrashLoopBackOff, as older versions show it.
	inLastStateWhileBackingOff
	// inLastStateWhileRunning is in its last state, while it runs again.
	inLastStateWhileRunning
)

// BackingOff is the state of a container that ended, as older versions of
// Kubernetes show it until it is restarted: it waits with CrashLoopBackOff,
// and its end is its last state.
var BackingOff mint.State[Container] = func(o mint.Order[Container]) mint.Order[Container] {
	return o.ThatHas(endShown, inLastStateWhileBackingOff)
}

// Recovered is the state of a container that ended, and runs again since: its
// end is its last state.
var Recovered mint.State[Container] = func(o mint.Order[Container]) mint.Order[Container] {
	return o.ThatHas(endShown, inLastStateWhileRunning)
}

// Unready is the state of a container that runs, but whose readiness probe
// fails.
var Unready mint.State[Container] = func(o mint.Order[Container]) mint.Order[Container] {
	return o.ThatHas(ready, false)
}

// AContainer mints a container named web that runs nginx, unless told
// otherwise. Its spec and its status have the same name and image; it is
// ready when it runs.
var AContainer = mint.A(func(f *mint.Facts[Container]) Container {
	image := f.Get(ContainerImage, "nginx:1.27")
	state, last := statesOf(f)
	return Container{
		Spec: core.Container{Name: "web", Image: image},
		Status: core.ContainerStatus{
			Name:                 "web",
			Image:                image,
			State:                state,
			LastTerminationState: last,
			Ready:                f.Get(ready, state.Running != nil),
			RestartCount:         f.Get(Restarts, 0),
		},
	}
})

// statesOf returns the state and the last state of a container: its end, if
// it ended, where the status shows it, or else its state alone.
func statesOf(f *mint.Facts[Container]) (state, last core.ContainerState) {
	end := endOf(f)
	if end == nil {
		return stateOf(f), core.ContainerState{}
	}
	switch f.Get(endShown, inState) {
	case inLastStateWhileBackingOff:
		backingOff := &core.ContainerStateWaiting{Reason: "CrashLoopBackOff"}
		return core.ContainerState{Waiting: backingOff}, core.ContainerState{Terminated: end}
	case inLastStateWhileRunning:
		return core.ContainerState{Running: &core.ContainerStateRunning{}}, core.ContainerState{Terminated: end}
	default:
		return core.ContainerState{Terminated: end}, core.ContainerState{}
	}
}

// endOf returns how the container ended, or nothing when it hasn't.
func endOf(f *mint.Facts[Container]) *core.ContainerStateTerminated {
	reason := f.Get(EndReason, "")
	if reason == "" {
		return nil
	}
	return &core.ContainerStateTerminated{
		Reason:   reason,
		ExitCode: f.Get(ExitCode, 0),
		Message:  f.Get(EndMessage, ""),
	}
}

// stateOf returns the state of a container that hasn't ended: that waits for
// a reason, with the kubelet's message, or that runs when there is none.
func stateOf(f *mint.Facts[Container]) core.ContainerState {
	if reason := f.Get(WaitingReason, ""); reason != "" {
		return core.ContainerState{Waiting: &core.ContainerStateWaiting{
			Reason:  reason,
			Message: f.Get(WaitingMessage, ""),
		}}
	}
	return core.ContainerState{Running: &core.ContainerStateRunning{}}
}
