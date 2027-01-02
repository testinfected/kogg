package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestDeploymentIsReadyWhenEveryReplicaIsUpdatedAndAvailable(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment))

	g.Expect(inspection.Ready).To(BeTrue())
}

func TestDeploymentIsNotReadyWhileSomeReplicasAreUnavailable(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 2).AndHas(Available, 1)))

	g.Expect(inspection.Ready).To(BeFalse())
}

func TestDeploymentNotReadySaysHowManyOfItsReplicasAreReady(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 2).AndHas(Available, 1)))

	g.Expect(inspection.Message).To(Equal("1 of 2 replicas ready"))
}

func TestDeploymentNotReadySaysTheImageOfItsPodsCantBePulled(t *testing.T) {
	// The first failure, the wait before the next try, and a name that
	// isn't an image's.
	for _, reason := range []string{"ErrImagePull", "ImagePullBackOff", "InvalidImageName"} {
		t.Run(reason, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Containers, AListOf(
				AContainer.ThatHas(ContainerImage, "registry.invalid/api:0.0.0").AndHas(WaitingReason, reason))))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal(`0 of 1 replicas ready: image "registry.invalid/api:0.0.0" can't be pulled`))
		})
	}
}

func TestDeploymentNotReadySaysWhyTheImageOfItsPodsCantBePulled(t *testing.T) {
	// Why Kogg says, for what the kubelet says through containerd, as Kind
	// gave it, before the next try or at the first failure; a wording Kogg
	// doesn't recognise gives the image alone.
	for why, said := range map[string]string{
		": not found":                    `Back-off pulling image "api:0.0.0": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/api:0.0.0": failed to resolve reference "docker.io/library/api:0.0.0": docker.io/library/api:0.0.0: not found`,
		": registry unreachable":         `failed to pull and unpack image "api:0.0.0": failed to resolve reference "api:0.0.0": failed to do request: Head "https://registry.invalid/v2/api/manifests/0.0.0": dial tcp: lookup registry.invalid on 10.89.1.1:53: no such host`,
		": not found, or access refused": `Back-off pulling image "api:0.0.0": ErrImagePull: failed to pull and unpack image "api:0.0.0": failed to resolve reference "api:0.0.0": failed to authorize: failed to fetch anonymous token: unexpected status from GET request to https://ghcr.io/token?scope=repository%3Atestinfected%2Fapi%3Apull&service=ghcr.io: 403 Forbidden`,
		"":                               `rpc error: code = Unknown desc = something new`,
	} {
		t.Run(why, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Containers, AListOf(
				AContainer.ThatHas(ContainerImage, "api:0.0.0").AndHas(WaitingReason, "ImagePullBackOff").AndHas(WaitingMessage, said))))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal(`0 of 1 replicas ready: image "api:0.0.0" can't be pulled` + why))
		})
	}
}

func TestDeploymentNotReadySaysWhatItsPodsMiss(t *testing.T) {
	// What the kubelet says, and what Kogg says in its place; a wording Kogg
	// doesn't recognise is quoted as is.
	for said, cause := range map[string]string{
		`secret "database" not found`:                                      `Secret "database" not found`,
		`configmap "settings" not found`:                                   `ConfigMap "settings" not found`,
		`couldn't find key username in Secret default/database`:            `key "username" not found in Secret "database"`,
		`couldn't find key color in ConfigMap default/settings-1`:          `key "color" not found in ConfigMap "settings-1"`,
		`failed to sync secret cache: timed out waiting for the condition`: `failed to sync secret cache: timed out waiting for the condition`,
	} {
		t.Run(said, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Containers, AListOf(
				AContainer.ThatHas(WaitingReason, "CreateContainerConfigError").AndHas(WaitingMessage, said))))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: " + cause))
		})
	}
}

func TestDeploymentNotReadySaysNoNodeCanRunItsPods(t *testing.T) {
	// What the scheduler says, with its advice on preemption or without, and
	// what Kogg keeps of it.
	for said, cause := range map[string]string{
		"0/1 nodes are available: 1 Insufficient memory. " +
			"preemption: 0/1 nodes are available: 1 Preemption is not helpful for scheduling.": "0/1 nodes are available: 1 Insufficient memory.",
		"0/1 nodes are available: 1 Insufficient memory.": "0/1 nodes are available: 1 Insufficient memory.",
	} {
		t.Run(said, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Unschedulable, said))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: pods can't be scheduled: " + cause))
		})
	}
}

func TestDeploymentNotReadySaysItsPodsCantBeCreated(t *testing.T) {
	// What the API server says, and what Kogg keeps of it; a wording Kogg
	// doesn't recognise is quoted as is.
	for said, cause := range map[string]string{
		`pods "api-f6774bb7b-mx89k" is forbidden: exceeded quota: no-pods, requested: pods=1, used: pods=0, limited: pods=0`: "exceeded quota: no-pods, requested: pods=1, used: pods=0, limited: pods=0",
		`admission webhook "policy.example.com" denied the request: pods must set a team label`:                              `admission webhook "policy.example.com" denied the request: pods must set a team label`,
	} {
		t.Run(said, func(t *testing.T) {
			g := NewWithT(t)
			d := Mint(ADeployment.ThatHas(Available, 0).AndHas(ReplicaFailure, said))

			inspection := inspect.Deployment(d)

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: pods can't be created: " + cause))
		})
	}
}

func TestDeploymentNotReadySaysTheReadinessProbeOfItsPodsFails(t *testing.T) {
	g := NewWithT(t)
	pod := Mint(APod.ThatHas(Containers, AListOf(AContainer.ThatIs(Unready))))

	inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

	g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: its readiness probe fails"))
}

func TestDeploymentNotReadySaysWhyTheContainersOfItsPodsEnd(t *testing.T) {
	// How the container ended, as Kubernetes 1.37 shows it in its state, or
	// as older versions show it in its last state while it backs off, and
	// what Kogg says of it.
	exit := AContainer.ThatHas(EndReason, "Error").AndHas(ExitCode, 3)
	memory := AContainer.ThatHas(EndReason, "OOMKilled").AndHas(ExitCode, 137)
	for name, c := range map[string]struct {
		container Order[Container]
		cause     string
	}{
		"exit":                {container: exit, cause: "the container exits with code 3, and is restarted"},
		"exit, backing off":   {container: exit.AndIs(BackingOff), cause: "the container exits with code 3, and is restarted"},
		"memory":              {container: memory, cause: "the container goes over its memory limit, and is restarted"},
		"memory, backing off": {container: memory.AndIs(BackingOff), cause: "the container goes over its memory limit, and is restarted"},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Containers, AListOf(c.container)))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: " + c.cause))
		})
	}
}

func TestDeploymentNotReadySaysTheContainersOfItsPodsCantStart(t *testing.T) {
	// What the runtime says, as Kind shows it, and the part Kogg keeps.
	said := `failed to create containerd task: failed to create shim task: OCI runtime create failed: ` +
		`runc create failed: unable to start container process: error during container init: ` +
		`exec: "/bin/api": stat /bin/api: no such file or directory`
	kept := `error during container init: exec: "/bin/api": stat /bin/api: no such file or directory`
	// Where the kubelet shows it: while the container waits to run it, once
	// it ended, as Kubernetes 1.37 shows it or as older versions do; and a
	// wording Kogg doesn't recognise, quoted as is.
	for name, c := range map[string]struct {
		container Order[Container]
		cause     string
	}{
		"waiting to run": {
			container: AContainer.ThatHas(WaitingReason, "RunContainerError").AndHas(WaitingMessage, said),
			cause:     kept,
		},
		"waiting to be created": {
			container: AContainer.ThatHas(WaitingReason, "CreateContainerError").AndHas(WaitingMessage, said),
			cause:     kept,
		},
		"ended": {
			container: AContainer.ThatHas(EndReason, "StartError").AndHas(ExitCode, 128).AndHas(EndMessage, said),
			cause:     kept,
		},
		"ended, backing off": {
			container: AContainer.ThatHas(EndReason, "StartError").AndHas(ExitCode, 128).AndHas(EndMessage, said).AndIs(BackingOff),
			cause:     kept,
		},
		"unknown wording": {
			container: AContainer.ThatHas(WaitingReason, "CreateContainerError").AndHas(WaitingMessage, "context deadline exceeded"),
			cause:     "context deadline exceeded",
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			pod := Mint(APod.ThatHas(Containers, AListOf(c.container)))

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), pod)

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: the container can't start: " + c.cause))
		})
	}
}

func TestDeploymentNotReadyGivesTheCauseThatComesFirst(t *testing.T) {
	cantPull := AContainer.ThatHas(ContainerImage, "registry.invalid/api:0.0.0").AndHas(WaitingReason, "ErrImagePull")
	// The cause of a Deployment comes before those of its pods, and that of a
	// pod before those of its containers; a real pod is never both
	// unschedulable and pulling, which is why only this test can tell.
	for first, c := range map[string]struct {
		deployment Order[*apps.Deployment]
		pod        Order[core.Pod]
		cause      string
	}{
		"creation before an image": {
			deployment: ADeployment.ThatHas(ReplicaFailure, "exceeded quota: no-pods"),
			pod:        APod.ThatHas(Containers, AListOf(cantPull)),
			cause:      "pods can't be created: exceeded quota: no-pods",
		},
		"scheduling before an image": {
			deployment: ADeployment,
			pod:        APod.ThatHas(Unschedulable, "0/1 nodes are available: 1 Insufficient memory.").AndHas(Containers, AListOf(cantPull)),
			cause:      "pods can't be scheduled: 0/1 nodes are available: 1 Insufficient memory.",
		},
	} {
		t.Run(first, func(t *testing.T) {
			g := NewWithT(t)

			inspection := inspect.Deployment(Mint(c.deployment.AndHas(Available, 0)), Mint(c.pod))

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready: " + c.cause))
		})
	}
}

func TestDeploymentNotReadyGivesTheCauseOfItsPodsThatComesFirst(t *testing.T) {
	exits := func(code int32) Order[Container] {
		return AContainer.ThatHas(EndReason, "Error").AndHas(ExitCode, code)
	}
	// The pods come in no order of their own, as the cache lists them: the
	// earliest cause wins, then the first pod by name among equals, so that
	// the message doesn't change with the order of the list.
	for first, c := range map[string]struct {
		pods  []Order[core.Pod]
		cause string
	}{
		"scheduling before an image, whatever the pod": {
			pods: []Order[core.Pod]{
				APod.ThatHas(PodName, "web-a").AndHas(Containers, AListOf(
					AContainer.ThatHas(ContainerImage, "registry.invalid/api:0.0.0").AndHas(WaitingReason, "ErrImagePull"))),
				APod.ThatHas(PodName, "web-b").AndHas(Unschedulable, "0/1 nodes are available: 1 Insufficient memory."),
			},
			cause: "pods can't be scheduled: 0/1 nodes are available: 1 Insufficient memory.",
		},
		"the first pod by name among equals": {
			pods: []Order[core.Pod]{
				APod.ThatHas(PodName, "web-b").AndHas(Containers, AListOf(exits(4))),
				APod.ThatHas(PodName, "web-a").AndHas(Containers, AListOf(exits(3))),
			},
			cause: "the container exits with code 3, and is restarted",
		},
	} {
		t.Run(first, func(t *testing.T) {
			g := NewWithT(t)
			var pods []core.Pod
			for _, pod := range c.pods {
				pods = append(pods, Mint(pod))
			}

			inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 2).AndHas(Available, 0)), pods...)

			g.Expect(inspection.Message).To(Equal("0 of 2 replicas ready: " + c.cause))
		})
	}
}

func TestDeploymentNotReadyGivesNoCauseWhenItsPodsAreFine(t *testing.T) {
	for name, pod := range map[string]Order[core.Pod]{
		"running":       APod,
		"being created": APod.ThatHas(Containers, AListOf(AContainer.ThatHas(WaitingReason, "ContainerCreating"))),
		"recovered":     APod.ThatHas(Containers, AListOf(AContainer.ThatHas(EndReason, "Error").AndHas(ExitCode, 3).AndIs(Recovered))),
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)

			inspection := inspect.Deployment(Mint(ADeployment.ThatHas(Available, 0)), Mint(pod))

			g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready"))
		})
	}
}

func TestDeploymentObservesItsReplicasAsAvailableOverDesired(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 2).AndHas(Available, 1)))

	g.Expect(inspection.Observations).To(HaveKeyWithValue("replicas", "1/2"))
}

func TestDeploymentReadyHasNoMessage(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment))

	g.Expect(inspection.Message).To(BeEmpty())
}

func TestDeploymentIsNotReadyBeforeItsControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.ThatIs(Unseen)))

	g.Expect(inspection.Ready).To(BeFalse())
}

func TestDeploymentIsNotReadyWhilePodsOfAnOlderTemplateRemain(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 2).AndHas(OldPods, 1)))

	g.Expect(inspection.Ready).To(BeFalse())
}

func TestDeploymentNotReadyDoesNotCountPodsOfAnOlderTemplateAsReady(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.ThatHas(OldPods, 1)))

	g.Expect(inspection.Message).To(Equal("0 of 1 replicas ready"))
}

func TestDeploymentDoesNotObservePodsOfAnOlderTemplateAsReadyReplicas(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.ThatHas(OldPods, 1)))

	g.Expect(inspection.Observations).To(HaveKeyWithValue("replicas", "0/1"))
}

func TestDeploymentScaledToZeroIsReadyOnceItsPodsAreGone(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Deployment(Mint(ADeployment.That(Wants, 0)))

	g.Expect(inspection.Ready).To(BeTrue())
}

func TestNoPodIsOfTheLatestChangeUntilItsDeploymentControllerSeesIt(t *testing.T) {
	g := NewWithT(t)
	deployment := Mint(ADeployment.ThatIs(Unseen))
	replicaSet := Mint(AReplicaSet.ThatIs(OwnedBy(TheSame(deployment))))

	pods := inspect.PodsOfLatestDeploymentChange(deployment,
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeOfADeploymentRecreatedSinceItsReplicaSetWasMade(t *testing.T) {
	g := NewWithT(t)
	replicaSet := Mint(AReplicaSet)

	pods := inspect.PodsOfLatestDeploymentChange(Mint(ADeployment.ThatIs(Recreated)),
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeOfADeploymentWithoutRevision(t *testing.T) {
	g := NewWithT(t)
	deployment := Mint(ADeployment.ThatIs(Unrevised))
	replicaSet := Mint(AReplicaSet.ThatIs(OwnedBy(TheSame(deployment))))

	pods := inspect.PodsOfLatestDeploymentChange(deployment,
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeUntilItsReplicaSetIsCached(t *testing.T) {
	g := NewWithT(t)

	pods := inspect.PodsOfLatestDeploymentChange(Mint(ADeployment), nil, []core.Pod{Mint(APod)})

	g.Expect(pods).To(BeEmpty())
}
