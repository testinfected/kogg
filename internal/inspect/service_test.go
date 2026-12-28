package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/internal/inspect"
)

func TestServiceObservesTheAddressItAnswersToInsideTheCluster(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Service(&core.Service{Name: "api", Namespace: "demo"})

	g.Expect(inspection.Observations).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestServiceIsReadyOnceItExists(t *testing.T) {
	g := NewWithT(t)

	inspection := inspect.Service(&core.Service{Name: "api", Namespace: "demo"})

	g.Expect(inspection.Ready).To(BeTrue())
}
