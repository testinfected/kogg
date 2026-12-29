//go:build acceptance

// Package namespace holds the acceptance steps on the namespace of a
// scenario, such as the policies of the cluster that apply to it.
package namespace

import (
	"context"

	"github.com/cucumber/godog"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// Steps are the steps on the namespace of a scenario.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the namespace allows no pods$`, s.forbidPods)
}

// forbidPods gives the namespace a quota of zero pods, so the cluster
// refuses to create any, as a policy would.
func (s Steps) forbidPods(ctx context.Context) error {
	return s.Client.Create(ctx, &core.ResourceQuota{
		Name:      "no-pods",
		Namespace: s.Namespace,
		Spec: core.ResourceQuotaSpec{
			Hard: core.ResourceList{core.ResourcePods: resource.MustParse("0")},
		},
	})
}
