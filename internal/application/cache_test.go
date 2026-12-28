package application_test

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/application"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestCacheHoldsOnlyThePodsOfComponents(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	run(t, ns, "web", Mint(APod.ThatHas(PodName, "web-1")))
	stray := Mint(APod.ThatHas(PodName, "stray"))
	stray.Namespace = ns
	g.Expect(k8s.Create(t.Context(), &stray)).To(Succeed())

	var pods core.PodList
	g.Expect(startCache(t).List(t.Context(), &pods, client.InNamespace(ns))).To(Succeed())

	g.Expect(namesOf(pods)).To(Equal([]string{"web-1"}))
}

// namesOf returns the names of the pods, in their order.
func namesOf(pods core.PodList) []string {
	names := make([]string, 0, len(pods.Items))
	for _, p := range pods.Items {
		names = append(names, p.Name)
	}
	return names
}

// startCache starts a cache of the envtest API server, as the manager of
// Kogg makes it, until the test ends, and waits until it runs. Listing a kind
// from it then waits until it holds what the API server has.
func startCache(t *testing.T) cache.Cache {
	t.Helper()
	g := NewWithT(t)
	options := application.CacheOptions()
	options.Scheme = k8s.Scheme()
	pods, err := cache.New(cfg, options)
	g.Expect(err).NotTo(HaveOccurred())
	go func() {
		g.Expect(pods.Start(t.Context())).To(Succeed())
	}()
	g.Expect(pods.WaitForCacheSync(t.Context())).To(BeTrue(), "cache started")
	return pods
}
