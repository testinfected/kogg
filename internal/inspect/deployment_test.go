package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"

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
