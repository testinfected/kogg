package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/stateless"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatelessComponentsAreMadeOfDeploymentsAndServices(t *testing.T) {
	g := NewWithT(t)

	kinds := stateless.Type{}.Kinds()

	g.Expect(kinds).To(ConsistOf(&apps.Deployment{}, &core.Service{}))
}

func TestExposedComponentIsRenderedAsItsDeploymentThenItsService(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed))

	rendered := stateless.Type{}.Render("shop", "demo", api)

	g.Expect(rendered.Resources()).To(HaveExactElements(
		And(
			HaveField("Object()", Equal(&apps.Deployment{Name: "api", Namespace: "demo"})),
			HaveField("Configuration()", Equal(stateless.Deployment("shop", "demo", api))),
		),
		And(
			HaveField("Object()", Equal(&core.Service{Name: "api", Namespace: "demo"})),
			HaveField("Configuration()", Equal(stateless.Service("shop", "demo", api))),
		),
	))
}

func TestComponentWithoutPortsIsRenderedAsItsDeploymentOnly(t *testing.T) {
	g := NewWithT(t)

	rendered := stateless.Type{}.Render("shop", "demo", Mint(AComponent))

	g.Expect(rendered.Resources()).To(HaveExactElements(
		HaveField("Object()", BeAssignableToTypeOf(&apps.Deployment{})),
	))
}

func TestRenderedComponentNotReadySaysWhyThePodsOfItsLatestChangeDontRun(t *testing.T) {
	g := NewWithT(t)
	rendered := stateless.Type{}.Render("shop", "demo", Mint(AComponent))
	deployment := Mint(ADeployment.ThatHas(Available, 0))
	replicaSet := Mint(AReplicaSet.ThatIs(OwnedBy(TheSame(deployment))))
	pod := Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))).AndHas(Containers, AListOf(
		AContainer.ThatHas(ContainerImage, "registry.invalid/web:0.0.0").AndHas(WaitingReason, "ErrImagePull"))))
	Applied(t, rendered, deployment)

	report, err := rendered.Report(component.Related{
		ReplicaSets: []apps.ReplicaSet{replicaSet},
		Pods:        []core.Pod{pod},
	})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Status.Message).To(Equal(`0 of 1 replicas ready: image "registry.invalid/web:0.0.0" can't be pulled`))
}

func TestRenderedComponentReportsTheAddressOfItsService(t *testing.T) {
	g := NewWithT(t)
	rendered := stateless.Type{}.Render("shop", "demo", Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)))
	Applied(t, rendered, Mint(ADeployment), &core.Service{Name: "api", Namespace: "demo"})

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Status.Observations).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestRenderedComponentReportsTheRolloutOfItsDeployment(t *testing.T) {
	g := NewWithT(t)
	rendered := stateless.Type{}.Render("shop", "demo", Mint(AComponent))
	Applied(t, rendered, Mint(ADeployment.That(Wants, 2).AndHas(OldPods, 1)))

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Rollout).To(Equal(inspect.Rollout{Updated: 2, Desired: 2, Old: 1}))
}
