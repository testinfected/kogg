package application

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatelessComponentRendersTheDeploymentOfItsName(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Type, "stateless").AndHas(Name, "api"))

	g.Expect(renders(shop(), api, &apps.Deployment{Name: "api"})).To(BeTrue())
}

func TestStatelessComponentDoesNotRenderTheDeploymentOfAnotherName(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Type, "stateless").AndHas(Name, "api"))

	g.Expect(renders(shop(), api, &apps.Deployment{Name: "web"})).To(BeFalse())
}

func TestStatelessComponentRendersItsServiceWhenExposed(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Type, "stateless").AndHas(Name, "api").AndIs(Exposed))

	g.Expect(renders(shop(), api, &core.Service{Name: "api"})).To(BeTrue())
}

func TestStatelessComponentRendersNoServiceWithoutPorts(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Type, "stateless").AndHas(Name, "api"))

	g.Expect(renders(shop(), api, &core.Service{Name: "api"})).To(BeFalse())
}

func TestComponentOfAnUnknownTypeMayRenderAnyResource(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Type, "imaginary").AndHas(Name, "db"))

	g.Expect(renders(shop(), db, &core.Service{Name: "db"})).To(BeTrue())
}

func TestStatelessComponentRendersNoStatefulSet(t *testing.T) {
	g := NewWithT(t)
	api := Mint(AComponent.ThatHas(Type, "stateless").AndHas(Name, "api"))

	g.Expect(renders(shop(), api, &apps.StatefulSet{Name: "api"})).To(BeFalse())
}
