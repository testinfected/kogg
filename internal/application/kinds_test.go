package application

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestResourceOfAKindItsTypeDoesNotDeclareIsAnError(t *testing.T) {
	g := NewWithT(t)
	resources := forgetful{}.Render("shop", "demo", Mint(AComponent)).Resources()

	err := checkKinds(forgetful{}, resources)

	g.Expect(err).To(MatchError("its type renders a Deployment, a kind it doesn't declare"))
}

// forgetful is a type that renders a Deployment, as stateless does, but
// declares Services only.
type forgetful struct {
	stateless.Type
}

func (forgetful) Kinds() []client.Object {
	return []client.Object{&core.Service{}}
}
