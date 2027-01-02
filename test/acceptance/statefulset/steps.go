//go:build acceptance

// Package statefulset holds the acceptance steps on the StatefulSets Kogg
// creates.
package statefulset

import (
	"context"
	"strconv"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// statefulSets are the columns of a table of StatefulSets.
var statefulSets = harness.Projection[apps.StatefulSet]{
	"name":     func(s apps.StatefulSet) string { return s.Name },
	"image":    image,
	"replicas": replicas,
}

// Steps are the steps on StatefulSets.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the StatefulSets are:$`, s.expectStatefulSets)
}

// expectStatefulSets checks that the StatefulSets of the scenario's
// namespace are those of the table, on the columns it has, and stay so.
func (s Steps) expectStatefulSets(ctx context.Context, table *godog.Table) error {
	expectations, err := harness.NewExpectations("StatefulSets", table, statefulSets)
	if err != nil {
		return err
	}
	return harness.Settles(func(g Gomega) {
		var list apps.StatefulSetList
		g.Expect(s.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
		g.Expect(expectations.Of(list.Items)).To(ConsistOf(expectations.Expected()))
	})
}

// image returns the image of the container of a StatefulSet, or nothing when
// it has none.
func image(s apps.StatefulSet) string {
	if len(s.Spec.Template.Spec.Containers) == 0 {
		return ""
	}
	return s.Spec.Template.Spec.Containers[0].Image
}

// replicas returns how many replicas a StatefulSet asks for, or nothing when
// it doesn't say.
func replicas(s apps.StatefulSet) string {
	if s.Spec.Replicas == nil {
		return ""
	}
	return strconv.Itoa(int(*s.Spec.Replicas))
}
