package builtin_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/builtin"
	"github.com/testinfected/kogg/internal/component/stateful"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestTypeOfAStatelessComponentIsStateless(t *testing.T) {
	g := NewWithT(t)

	found, err := builtin.TypeOf(Mint(AComponent.ThatHas(Type, "stateless")))

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(found).To(Equal(stateless.Type{}))
}

func TestTypeOfAStatefulComponentIsStateful(t *testing.T) {
	g := NewWithT(t)

	found, err := builtin.TypeOf(Mint(AComponent.ThatHas(Type, "stateful")))

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(found).To(Equal(stateful.Type{}))
}

func TestKindsAreThoseOfEveryTypeEachOnce(t *testing.T) {
	g := NewWithT(t)

	g.Expect(builtin.Kinds()).To(ConsistOf(&apps.Deployment{}, &core.Service{}, &apps.StatefulSet{}))
}

func TestTypeOfAComponentOfAnUnknownTypeIsAnError(t *testing.T) {
	g := NewWithT(t)

	_, err := builtin.TypeOf(Mint(AComponent.ThatHas(Type, "imaginary")))

	g.Expect(err).To(MatchError(`unknown type "imaginary"`))
}
