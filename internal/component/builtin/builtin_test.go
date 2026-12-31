package builtin_test

import (
	"testing"

	. "github.com/onsi/gomega"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/builtin"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestTypeOfAStatelessComponentIsStateless(t *testing.T) {
	g := NewWithT(t)

	found, err := builtin.TypeOf(Mint(AComponent.ThatHas(Type, "stateless")))

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(found).To(Equal(stateless.Type{}))
}

func TestTypeOfAComponentOfAnUnknownTypeIsAnError(t *testing.T) {
	g := NewWithT(t)

	_, err := builtin.TypeOf(Mint(AComponent.ThatHas(Type, "imaginary")))

	g.Expect(err).To(MatchError(`unknown type "imaginary"`))
}
