package stateless_test

import (
	"encoding/json"
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/stateless"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatelessComponentIsJudgedFromItsReplicaSetsAndPods(t *testing.T) {
	g := NewWithT(t)

	needs := stateless.Type{}.Needs()

	g.Expect(needs).To(ConsistOf(component.ReplicaSets, component.Pods))
}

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
	applied(t, rendered, deployment)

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
	applied(t, rendered, Mint(ADeployment), &core.Service{Name: "api", Namespace: "demo"})

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Status.Observations).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestRenderedComponentReportsTheRolloutOfItsDeployment(t *testing.T) {
	g := NewWithT(t)
	rendered := stateless.Type{}.Render("shop", "demo", Mint(AComponent))
	applied(t, rendered, Mint(ADeployment.That(Wants, 2).AndHas(OldPods, 1)))

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Rollout).To(Equal(inspect.Rollout{Updated: 2, Desired: 2, Old: 1}))
}

// applied writes into the configurations of rendered the resources the API
// server stored, in the same order, as the client does with the response of
// an apply.
func applied(t *testing.T, rendered component.Rendered, stored ...client.Object) {
	t.Helper()
	g := NewWithT(t)
	resources := rendered.Resources()
	g.Expect(stored).To(HaveLen(len(resources)), "stored resources, one for each rendered")
	for i, resource := range resources {
		response, err := json.Marshal(stored[i])
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(json.Unmarshal(response, resource.Configuration())).To(Succeed())
	}
}
