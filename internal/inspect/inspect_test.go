package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/internal/inspect"
)

func TestMergedObservationsHoldThoseOfEachResource(t *testing.T) {
	g := NewWithT(t)

	merged := inspect.Merge(map[string]string{"replicas": "1/2"}, map[string]string{"address": "api.demo.svc.cluster.local"})

	g.Expect(merged).To(Equal(map[string]string{"replicas": "1/2", "address": "api.demo.svc.cluster.local"}))
}

func TestMergingLeavesTheObservationsOfEachResourceUnchanged(t *testing.T) {
	g := NewWithT(t)
	workload := map[string]string{"replicas": "1/2"}

	inspect.Merge(workload, map[string]string{"address": "api.demo.svc.cluster.local"})

	g.Expect(workload).To(Equal(map[string]string{"replicas": "1/2"}))
}

func TestLaterObservationOfTheSameFactWins(t *testing.T) {
	g := NewWithT(t)

	merged := inspect.Merge(map[string]string{"replicas": "1/2"}, map[string]string{"replicas": "2/2"})

	g.Expect(merged).To(HaveKeyWithValue("replicas", "2/2"))
}
