package application

import (
	"testing"

	. "github.com/onsi/gomega"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestNeedKoggCannotReadIsAnError(t *testing.T) {
	g := NewWithT(t)
	reconciler := &Reconciler{}

	_, err := reconciler.relatedTo(t.Context(), shop(), Mint(AComponent), []component.Need{"imaginary"})

	g.Expect(err).To(MatchError(`unknown need "imaginary"`))
}
