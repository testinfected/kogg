package component_test

import (
	"testing"

	. "github.com/onsi/gomega"
	kube "k8s.io/api/apps/v1" //nolint:importas // the apply configurations of apps are apps here
	core "k8s.io/api/core/v1"
	apps "k8s.io/client-go/applyconfigurations/apps/v1"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"

	"github.com/testinfected/kogg/internal/component"
)

func TestResourceIsAppliedWithItsOwner(t *testing.T) {
	g := NewWithT(t)
	web := component.NewResource(&kube.Deployment{Name: "web", Namespace: "demo"}, apps.Deployment("web", "demo"))
	shop := meta.OwnerReference().WithKind("Application").WithName("shop")

	web.OwnedBy(shop)

	g.Expect(web.Configuration()).To(HaveField("OwnerReferences", HaveExactElements(*shop)))
}

func TestResourceThatCannotBeReadAsAppliedIsNamed(t *testing.T) {
	g := NewWithT(t)
	web := component.NewResource(&kube.Deployment{Name: "web", Namespace: "demo"},
		apps.Deployment("web", "demo").WithSpec(apps.DeploymentSpec().
			WithSelector(meta.LabelSelector().WithMatchLabels(map[string]string{"app": "web"}))))

	// A Service has a selector too, of another shape
	err := web.ReadAs(&core.Service{})

	g.Expect(err).To(MatchError(HavePrefix(`failed to read Deployment "web" as applied: `)))
}
