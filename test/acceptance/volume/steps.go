//go:build acceptance

// Package volume holds the acceptance steps on the volumes of the replicas,
// seen through their claims.
package volume

import (
	"context"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/test/acceptance/harness"
)

// volumes are the columns of a table of volumes.
var volumes = harness.Projection[core.PersistentVolumeClaim]{
	"name":          func(c core.PersistentVolumeClaim) string { return c.Name },
	"size":          func(c core.PersistentVolumeClaim) string { return c.Spec.Resources.Requests.Storage().String() },
	"storage class": storageClass,
	"application":   func(c core.PersistentVolumeClaim) string { return c.Labels[v1alpha1.ApplicationLabel] },
	"component":     func(c core.PersistentVolumeClaim) string { return c.Labels[v1alpha1.ComponentLabel] },
}

// Steps are the steps on volumes.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the volumes are:$`, s.expectVolumes)
}

// expectVolumes checks that the volumes claimed in the scenario's namespace
// are those of the table, on the columns it has.
func (s Steps) expectVolumes(ctx context.Context, table *godog.Table) error {
	expectations, err := harness.NewExpectations("volumes", table, volumes)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		g.Expect(expectations.Of(s.list(ctx, g))).To(ConsistOf(expectations.Expected()))
	})
}

// storageClass returns the storage class of the claim, or nothing when it
// has none yet.
func storageClass(c core.PersistentVolumeClaim) string {
	if c.Spec.StorageClassName == nil {
		return ""
	}
	return *c.Spec.StorageClassName
}

func (s Steps) list(ctx context.Context, g Gomega) []core.PersistentVolumeClaim {
	var list core.PersistentVolumeClaimList
	g.Expect(s.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
	return list.Items
}
