package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestRolloutIsNotDoneWhilePodsOfAnOlderTemplateRemain(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.RolloutOfDeployment(Mint(ADeployment.ThatHas(OldPods, 1)))

	g.Expect(rollout.Done()).To(BeFalse())
}

func TestRolloutIsNotDoneBeforeTheDeploymentControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.RolloutOfDeployment(Mint(ADeployment.ThatIs(Unseen)))

	g.Expect(rollout.Done()).To(BeFalse())
}

func TestRolloutOfAStatefulSetSaysHowManyOfItsReplicasAreUpdated(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.RolloutOfStatefulSet(Mint(AStatefulSet.That(Runs, 2).AndHas(Outdated, 1)))

	g.Expect(rollout.Done()).To(BeFalse())
	g.Expect(rollout.String()).To(Equal("1 of 2 replicas updated"))
}

func TestRolloutOfAStatefulSetScaledDownIsNotDoneWhileAnOutdatedReplicaRemains(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.RolloutOfStatefulSet(Mint(AStatefulSet.That(Runs, 1).AndHas(Surplus, 1).AndHas(Outdated, 1)))

	g.Expect(rollout.Done()).To(BeFalse())
	g.Expect(rollout.String()).To(Equal("1 of 1 replicas updated, 1 old replica left"))
}

func TestRolloutOfAStatefulSetIsNotDoneBeforeItsControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.RolloutOfStatefulSet(Mint(AStatefulSet.ThatIs(Unobserved)))

	g.Expect(rollout.Done()).To(BeFalse())
}

func TestRolloutSaysHowManyOfTheDesiredReplicasAreUpdated(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.Rollout{Updated: 1, Desired: 2}

	g.Expect(rollout.String()).To(Equal("1 of 2 replicas updated"))
}

func TestRolloutSaysAnOldReplicaIsLeft(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.Rollout{Updated: 1, Desired: 1, Old: 1}

	g.Expect(rollout.String()).To(Equal("1 of 1 replicas updated, 1 old replica left"))
}

func TestRolloutSaysHowManyOldReplicasAreLeft(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.Rollout{Updated: 2, Desired: 2, Old: 2}

	g.Expect(rollout.String()).To(Equal("2 of 2 replicas updated, 2 old replicas left"))
}
