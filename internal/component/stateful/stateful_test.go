package stateful_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/container"
	"github.com/testinfected/kogg/internal/component/stateful"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatefulSetIsNamedAfterTheComponentAndNamesItsPodsUnderItsService(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Name, "db"))

	s := stateful.StatefulSet("shop", "demo", db)

	g.Expect(s.Name).To(HaveValue(Equal("db")))
	g.Expect(s.Namespace).To(HaveValue(Equal("demo")))
	g.Expect(s.Spec.ServiceName).To(Equal(stateful.Service("shop", "demo", db).Name))
}

func TestStatefulSetRunsTheContainerOfTheComponentWithItsReplicas(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Name, "db").AndHas(Replicas, 2))

	s := stateful.StatefulSet("shop", "demo", db)

	g.Expect(s.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
	g.Expect(s.Spec.Template.Spec).To(HaveField("Containers", HaveExactElements(*container.Of(db))))
}

func TestStatefulSetStartsAndReplacesItsPodsInOrder(t *testing.T) {
	g := NewWithT(t)

	s := stateful.StatefulSet("shop", "demo", Mint(AComponent))

	g.Expect(s.Spec.PodManagementPolicy).To(HaveValue(BeEquivalentTo("OrderedReady")))
	g.Expect(s.Spec.UpdateStrategy).To(HaveField("Type", HaveValue(BeEquivalentTo("RollingUpdate"))))
}

func TestStatefulSetAndItsPodsAreLabelled(t *testing.T) {
	g := NewWithT(t)

	s := stateful.StatefulSet("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))

	labels := map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "db",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}
	g.Expect(s.Labels).To(Equal(labels))
	g.Expect(s.Spec.Template).To(HaveField("Labels", Equal(labels)))
}

func TestStatefulSetSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	s := stateful.StatefulSet("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))

	g.Expect(s.Spec.Selector).To(HaveField("MatchLabels", Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "db",
	})))
}

func TestServiceIsNamedAfterTheComponentAndHasNoAddressOfItsOwn(t *testing.T) {
	g := NewWithT(t)

	s := stateful.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))

	g.Expect(s.Name).To(HaveValue(Equal("db")))
	g.Expect(s.Namespace).To(HaveValue(Equal("demo")))
	g.Expect(s.Spec.Type).To(HaveValue(BeEquivalentTo("ClusterIP")))
	g.Expect(s.Spec.ClusterIP).To(HaveValue(Equal("None")))
}

func TestServiceExposesEachPortOnTheSameNumber(t *testing.T) {
	g := NewWithT(t)

	db := AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 5432, Name: "sql"}, {Port: 9187, Name: "metrics"}})

	s := stateful.Service("shop", "demo", Mint(db))

	g.Expect(s.Spec.Ports).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("sql"))), HaveField("Port", HaveValue(BeEquivalentTo(5432))), HaveField("TargetPort.IntVal", BeEquivalentTo(5432)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("Name", HaveValue(Equal("metrics"))), HaveField("Port", HaveValue(BeEquivalentTo(9187))), HaveField("TargetPort.IntVal", BeEquivalentTo(9187)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestServiceIsLabelledAndSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	s := stateful.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "db")))

	g.Expect(s.Labels).To(Equal(map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "db",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}))
	g.Expect(s.Spec.Selector).To(Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "db",
	}))
}
