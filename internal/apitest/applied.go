package apitest

import (
	"encoding/json"
	"testing"

	"github.com/onsi/gomega"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/internal/component"
)

// Applied writes into the configurations of rendered the resources the API
// server stored, in the same order, as the client does with the response of
// an apply.
func Applied(t *testing.T, rendered component.Rendered, stored ...client.Object) {
	t.Helper()
	g := gomega.NewWithT(t)
	resources := rendered.Resources()
	g.Expect(stored).To(gomega.HaveLen(len(resources)), "stored resources, one for each rendered")
	for i, resource := range resources {
		response, err := json.Marshal(stored[i])
		g.Expect(err).NotTo(gomega.HaveOccurred())
		g.Expect(json.Unmarshal(response, resource.Configuration())).To(gomega.Succeed())
	}
}
