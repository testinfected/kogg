package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestRolloutIsNotDoneWhilePodsOfAnOlderTemplateRemain(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.RolloutOf(Mint(aDeployment.ThatHas(oldPods, 1)))

	g.Expect(rollout.Done()).To(BeFalse())
}

func TestRolloutIsNotDoneBeforeTheDeploymentControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.RolloutOf(Mint(aDeployment.ThatIs(unseen)))

	g.Expect(rollout.Done()).To(BeFalse())
}

func TestRolloutSaysHowManyOfTheDesiredReplicasAreUpdated(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.Rollout{Updated: 1, Desired: 2}

	g.Expect(rollout.String()).To(Equal("1 of 2 replicas updated"))
}

func TestRolloutSaysAnOldReplicaIsLeft(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.Rollout{Updated: 1, Desired: 1, Old: 1}

	g.Expect(rollout.String()).To(Equal("1 of 1 replicas updated, 1 old replica left"))
}

func TestRolloutSaysHowManyOldReplicasAreLeft(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.Rollout{Updated: 2, Desired: 2, Old: 2}

	g.Expect(rollout.String()).To(Equal("2 of 2 replicas updated, 2 old replicas left"))
}
