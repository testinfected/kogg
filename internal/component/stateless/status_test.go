package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

// worker is the Service of a component that has none: it isn't exposed.
var worker *core.Service

func TestStatusIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent.ThatHas(Name, "mailer")), Mint(ADeployment), worker)

	g.Expect(status.Name).To(Equal("mailer"))
}

func TestComponentIsReadyWhenItsDeploymentIs(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(ADeployment), worker)

	g.Expect(status.Ready).To(BeTrue())
	g.Expect(status.Message).To(BeEmpty())
}

func TestComponentNotReadySaysWhyItsDeploymentIsNot(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(ADeployment.That(Wants, 2).AndHas(Available, 1)), worker)

	g.Expect(status.Ready).To(BeFalse())
	g.Expect(status.Message).To(Equal("1 of 2 replicas ready"))
}

func TestComponentNotReadySaysWhyItsPodsDontRun(t *testing.T) {
	g := NewWithT(t)
	pod := Mint(APod.ThatHas(Containers, AListOf(
		AContainer.ThatHas(ContainerImage, "registry.invalid/api:0.0.0").AndHas(WaitingReason, "ErrImagePull"))))

	status := stateless.Status(Mint(AComponent), Mint(ADeployment.ThatHas(Available, 0)), worker, pod)

	g.Expect(status.Message).To(Equal(`0 of 1 replicas ready: image "registry.invalid/api:0.0.0" can't be pulled`))
}

func TestComponentReportsTheReplicasOfItsDeployment(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(ADeployment.That(Wants, 2).AndHas(Available, 1)), worker)

	g.Expect(status.Observations).To(HaveKeyWithValue("replicas", "1/2"))
}

func TestExposedComponentReportsTheAddressOfItsService(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)), Mint(ADeployment), &core.Service{Name: "api", Namespace: "demo"})

	g.Expect(status.Observations).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestComponentWithoutServiceReportsNoAddress(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(ADeployment), worker)

	g.Expect(status.Observations).NotTo(HaveKey("address"))
}
