package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatefulSetIsReadyOnceEveryReplicaIsUpdatedAndReady(t *testing.T) {
	cases := []struct {
		situation string
		order     Order[*apps.StatefulSet]
		ready     bool
	}{
		{"every replica updated and ready", AStatefulSet.That(Runs, 2), true},
		{"a replica not ready", AStatefulSet.That(Runs, 2).AndHas(ReadyPods, 1), false},
		{"a replica still to be updated", AStatefulSet.That(Runs, 2).AndHas(Outdated, 1), false},
		{"scaled down, with an outdated replica left", AStatefulSet.That(Runs, 1).AndHas(Surplus, 1).AndHas(Outdated, 1), false},
		{"a change its controller hasn't seen", AStatefulSet.ThatIs(Unobserved), false},
		{"scaled to zero, its pods gone", AStatefulSet.That(Runs, 0), true},
		{"scaled to zero, with a pod left", AStatefulSet.That(Runs, 0).AndHas(Surplus, 1), false},
	}
	for _, c := range cases {
		t.Run(c.situation, func(t *testing.T) {
			g := NewWithT(t)

			g.Expect(inspect.StatefulSet(Mint(c.order)).Ready).To(Equal(c.ready))
		})
	}
}

func TestStatefulSetNotReadySaysHowManyOfItsReplicasAreReady(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.StatefulSet(Mint(AStatefulSet.That(Runs, 2).AndHas(ReadyPods, 1)))

	g.Expect(inspection.Message).To(Equal("1 of 2 replicas ready"))
}

func TestStatefulSetNotReadyDoesNotCountOutdatedReplicasAsReady(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.StatefulSet(Mint(AStatefulSet.That(Runs, 2).AndHas(Outdated, 1)))

	g.Expect(inspection.Message).To(Equal("1 of 2 replicas ready"))
}

func TestStatefulSetReadyHasNoMessage(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.StatefulSet(Mint(AStatefulSet))

	g.Expect(inspection.Message).To(BeEmpty())
}

func TestStatefulSetObservesItsReplicasAsReadyOverDesired(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.StatefulSet(Mint(AStatefulSet.That(Runs, 2).AndHas(ReadyPods, 1)))

	g.Expect(inspection.Observations).To(HaveKeyWithValue("replicas", "1/2"))
}
