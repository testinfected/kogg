package application

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/testinfected/kogg/internal/apitest"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestRelatedObjectsOfAKindKoggDoesNotReadAreAnError(t *testing.T) {
	g := NewWithT(t)
	reconciler := &Reconciler{}

	_, err := reconciler.relatedTo(t.Context(), shop(), Mint(AComponent), []client.Object{&core.Secret{}})

	g.Expect(err).To(MatchError("it is judged from a Secret, a kind Kogg doesn't read"))
}
