package stateful_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/stateful"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatefulComponentsAreMadeOfServicesAndStatefulSets(t *testing.T) {
	g := NewWithT(t)

	kinds := stateful.Type{}.Kinds()

	g.Expect(kinds).To(ConsistOf(&core.Service{}, &apps.StatefulSet{}))
}

func TestStatefulComponentIsRenderedAsItsServiceThenItsStatefulSet(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Name, "db"))

	rendered := stateful.Type{}.Render("shop", "demo", db)

	g.Expect(rendered.Resources()).To(HaveExactElements(
		And(
			HaveField("Object()", Equal(&core.Service{Name: "db", Namespace: "demo"})),
			HaveField("Configuration()", Equal(stateful.Service("shop", "demo", db))),
		),
		And(
			HaveField("Object()", Equal(&apps.StatefulSet{Name: "db", Namespace: "demo"})),
			HaveField("Configuration()", Equal(stateful.StatefulSet("shop", "demo", db))),
		),
	))
}

func TestRenderedComponentReportsTheHealthOfItsStatefulSet(t *testing.T) {
	g := NewWithT(t)
	rendered := stateful.Type{}.Render("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))
	Applied(t, rendered, &core.Service{}, Mint(AStatefulSet.That(Runs, 2).AndHas(ReadyPods, 1)))

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Status).To(And(
		HaveField("Name", "db"),
		HaveField("Ready", false),
		HaveField("Message", "1 of 2 replicas ready"),
		HaveField("Observations", HaveKeyWithValue("replicas", "1/2")),
	))
}

func TestRenderedComponentReportsTheAddressOfItsService(t *testing.T) {
	g := NewWithT(t)
	rendered := stateful.Type{}.Render("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))
	Applied(t, rendered, &core.Service{Name: "db", Namespace: "demo"}, Mint(AStatefulSet))

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Status.Observations).To(HaveKeyWithValue("address", "db.demo.svc.cluster.local"))
}

func TestRenderedComponentReportsTheRolloutOfItsStatefulSet(t *testing.T) {
	g := NewWithT(t)
	rendered := stateful.Type{}.Render("shop", "demo", Mint(AComponent))
	Applied(t, rendered, &core.Service{}, Mint(AStatefulSet.That(Runs, 3).AndHas(Outdated, 1)))

	report, err := rendered.Report(component.Related{})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(report.Rollout).To(Equal(inspect.Rollout{Updated: 2, Desired: 3}))
}
