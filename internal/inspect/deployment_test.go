package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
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
