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

func TestDeploymentNotReadyGivesNoCauseWhenItsPodsAreFine(t *testing.T) {
	for name, pod := range map[string]Order[core.Pod]{
		"running":       APod,
		"being created": APod.ThatHas(Containers, AListOf(AContainer.ThatHas(WaitingReason, "ContainerCreating"))),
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
