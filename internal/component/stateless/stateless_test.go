package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/container"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestDeploymentIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent.ThatHas(Name, "mailer")))

	g.Expect(d.Name).To(HaveValue(Equal("mailer")))
	g.Expect(d.Namespace).To(HaveValue(Equal("demo")))
}

func TestDeploymentRunsTheContainerOfTheComponentWithItsReplicas(t *testing.T) {
	g := NewWithT(t)
	mailer := Mint(AComponent.ThatHas(Name, "mailer").AndHas(Replicas, 2))

	d := stateless.Deployment("shop", "demo", mailer)

	g.Expect(d.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
	g.Expect(d.Spec.Template.Spec.Containers).To(HaveExactElements(*container.Of(mailer)))
}

func TestDeploymentLeavesReplicasToKubernetesWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Replicas).To(BeNil())
}

func TestDeploymentAndItsPodsAreLabelled(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	labels := map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "web",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}
	g.Expect(d.Labels).To(Equal(labels))
	g.Expect(d.Spec.Template.Labels).To(Equal(labels))
}

func TestDeploymentSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Selector.MatchLabels).To(Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "web",
	}))
}

func TestComponentWithoutPortsIsNotExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(Mint(AComponent))).To(BeFalse())
}

func TestComponentWithPortsIsExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(Mint(AComponent.ThatIs(Exposed)))).To(BeTrue())
}

func TestServiceIsNamedAfterTheComponentAndClusterInternal(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)))

	g.Expect(s.Name).To(HaveValue(Equal("api")))
	g.Expect(s.Namespace).To(HaveValue(Equal("demo")))
	g.Expect(s.Spec.Type).To(HaveValue(BeEquivalentTo("ClusterIP")))
}

func TestServiceExposesEachPortOnTheSameNumber(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 8080, Name: "http"}, {Port: 9090, Name: "metrics"}})

	s := stateless.Service("shop", "demo", Mint(api))

	g.Expect(s.Spec.Ports).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("http"))), HaveField("Port", HaveValue(BeEquivalentTo(8080))), HaveField("TargetPort.IntVal", BeEquivalentTo(8080)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("Name", HaveValue(Equal("metrics"))), HaveField("Port", HaveValue(BeEquivalentTo(9090))), HaveField("TargetPort.IntVal", BeEquivalentTo(9090)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestServiceIsLabelledAndSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)))

	g.Expect(s.Labels).To(Equal(map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "api",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}))
	g.Expect(s.Spec.Selector).To(Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "api",
	}))
}
