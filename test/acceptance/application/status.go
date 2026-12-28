//go:build acceptance

package application

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// observed is what the application developer reads of an Application: its
// generation and its status, as plain YAML.
type observed struct {
	Metadata struct {
		Generation int64 `json:"generation"`
	} `json:"metadata"`
	Status struct {
		ObservedGeneration int64            `json:"observedGeneration"`
		Conditions         []meta.Condition `json:"conditions"`
		Components         []component      `json:"components"`
	} `json:"status"`
}

// component is what the application developer reads of the status of a
// component.
type component struct {
	Name         string            `json:"name"`
	Ready        bool              `json:"ready"`
	Message      string            `json:"message"`
	Observations map[string]string `json:"observations"`
}

// components are the columns of a table of components.
var components = harness.Projection[component]{
	"name":    func(c component) string { return c.Name },
	"ready":   func(c component) string { return strconv.FormatBool(c.Ready) },
	"message": func(c component) string { return c.Message },
}

// registerStatus registers the steps on the status of Applications.
func (s Steps) registerStatus(sc *godog.ScenarioContext) {
	sc.Step(`^the status of the Application "([^"]*)" describes its latest generation$`, s.expectLatestGeneration)
	sc.Step(`^the Application "([^"]*)" is ready$`, s.expectReady)
	sc.Step(`^the Application "([^"]*)" is not ready, with the reason "([^"]*)" and a message containing "([^"]*)"$`, s.expectNotReady)
	sc.Step(`^the Application "([^"]*)" is reconciling, with the reason "([^"]*)" and a message containing "([^"]*)"$`, s.expectReconciling)
	sc.Step(`^the Application "([^"]*)" is not reconciling$`, s.expectNoCondition("Reconciling"))
	sc.Step(`^the Application "([^"]*)" is stalled, with the reason "([^"]*)"$`, s.expectStalled)
	sc.Step(`^the Application "([^"]*)" is not stalled$`, s.expectNoCondition("Stalled"))
	sc.Step(`^the components of the Application "([^"]*)" are:$`, s.expectComponents)
	sc.Step(`^the component "([^"]*)" of the Application "([^"]*)" is ready$`, s.expectComponentReady)
	sc.Step(`^the component "([^"]*)" of the Application "([^"]*)" is not ready, with a message containing "([^"]*)"$`, s.expectComponentNotReady)
	sc.Step(`^the observations of the component "([^"]*)" of the Application "([^"]*)" are:$`, s.expectObservations)
}

// expectLatestGeneration waits until the status and each of its conditions
// describe the latest generation of the Application.
func (s Steps) expectLatestGeneration(ctx context.Context, name string) error {
	return harness.Eventually(func(g Gomega) {
		app := s.latest(ctx, g, name)
		g.Expect(app.Status.Conditions).To(HaveEach(HaveField("ObservedGeneration", app.Metadata.Generation)),
			"generation each condition of the Application %s describes", name)
	})
}

// expectNotReady waits until the Application is not ready, as of its latest
// generation, with the reason and a message containing text.
func (s Steps) expectNotReady(ctx context.Context, name, reason, text string) error {
	return s.expectCondition(ctx, name, "Ready",
		HaveField("Status", meta.ConditionFalse),
		HaveField("Reason", reason),
		HaveField("Message", ContainSubstring(text)),
	)
}

// expectReconciling waits until the Application is reconciling, as of its
// latest generation, with the reason and a message containing text.
func (s Steps) expectReconciling(ctx context.Context, name, reason, text string) error {
	return s.expectCondition(ctx, name, "Reconciling",
		HaveField("Status", meta.ConditionTrue),
		HaveField("Reason", reason),
		HaveField("Message", ContainSubstring(text)),
	)
}

// expectStalled waits until the Application is stalled, as of its latest
// generation, with the reason.
func (s Steps) expectStalled(ctx context.Context, name, reason string) error {
	return s.expectCondition(ctx, name, "Stalled",
		HaveField("Status", meta.ConditionTrue),
		HaveField("Reason", reason),
	)
}

// expectCondition waits until the condition of the Application describes its
// latest generation, and its fields match.
func (s Steps) expectCondition(ctx context.Context, name, condition string, fields ...types.GomegaMatcher) error {
	return harness.Eventually(func(g Gomega) {
		app := s.latest(ctx, g, name)
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, condition)).
			To(HaveValue(And(HaveField("ObservedGeneration", app.Metadata.Generation), And(fields...))),
				"%s condition of the Application %s", condition, name)
	})
}

// expectNoCondition returns a step that waits until the Application settles
// on its latest generation without the condition: an abnormal condition is
// only present while true.
func (s Steps) expectNoCondition(condition string) func(ctx context.Context, name string) error {
	return func(ctx context.Context, name string) error {
		return harness.Settles(func(g Gomega) {
			app := s.latest(ctx, g, name)
			g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, condition)).To(BeNil(),
				"%s condition of the Application %s", condition, name)
		})
	}
}

// expectReady waits until the Application is ready, as of its latest
// generation.
func (s Steps) expectReady(ctx context.Context, name string) error {
	return s.expectCondition(ctx, name, "Ready", HaveField("Status", meta.ConditionTrue))
}

// expectComponents waits until the components of the Application report
// what the table says, in its order. Only the columns of the table are
// compared.
func (s Steps) expectComponents(ctx context.Context, name string, table *godog.Table) error {
	expectations, err := harness.NewExpectations("components", table, components)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		app := s.latest(ctx, g, name)
		g.Expect(expectations.Of(app.Status.Components)).To(Equal(expectations.Expected()), "components of the Application %s", name)
	})
}

// expectComponentReady waits until the component of the Application is
// ready.
func (s Steps) expectComponentReady(ctx context.Context, name, app string) error {
	return harness.Eventually(func(g Gomega) {
		c := s.latestComponent(ctx, g, app, name)
		g.Expect(c.Ready).To(BeTrue(), "readiness of component %s of the Application %s", name, app)
	})
}

// expectComponentNotReady waits until the component of the Application is
// not ready, with a message that contains the text: only the part that
// matters to the scenario, such as the replicas without the cause.
func (s Steps) expectComponentNotReady(ctx context.Context, name, app, message string) error {
	return harness.Eventually(func(g Gomega) {
		c := s.latestComponent(ctx, g, app, name)
		g.Expect(c.Ready).To(BeFalse(), "readiness of component %s of the Application %s", name, app)
		g.Expect(c.Message).To(ContainSubstring(message), "message of component %s of the Application %s", name, app)
	})
}

// latestComponent returns the component of that name in the status of the
// latest version of the Application app. It fails through g when the status
// has no such component, so that the step waiting for it tries again.
func (s Steps) latestComponent(ctx context.Context, g Gomega, app string, name string) component {
	latest := s.latest(ctx, g, app)
	components := latest.Status.Components
	i := slices.IndexFunc(components, func(c component) bool { return c.Name == name })
	g.Expect(i).NotTo(Equal(-1), "component %s of the Application %s", name, app)
	return components[i]
}

// expectObservations waits until the component of the Application reports
// the observations of the table, and no others. The table has one
// observation per row, its name then its value, where <namespace> stands for
// the namespace of the scenario.
func (s Steps) expectObservations(ctx context.Context, name, app string, table *godog.Table) error {
	expected := map[string]string{}
	for _, r := range table.Rows {
		if len(r.Cells) != 2 {
			return fmt.Errorf("a row of observations must have a name and a value, not %d cells", len(r.Cells))
		}
		expected[r.Cells[0].Value] = strings.ReplaceAll(r.Cells[1].Value, "<namespace>", s.Namespace)
	}
	return harness.Eventually(func(g Gomega) {
		c := s.latestComponent(ctx, g, app, name)
		g.Expect(c.Observations).To(Equal(expected), "observations of the component %s of the Application %s", name, app)
	})
}

// latest reads the Application, and checks that its status describes its
// latest generation: the status of an earlier one may no longer hold.
func (s Steps) latest(ctx context.Context, g Gomega, name string) observed {
	u, err := s.Dynamic.Resource(Resource).Namespace(s.Namespace).Get(ctx, name, meta.GetOptions{})
	g.Expect(err).NotTo(HaveOccurred())
	var app observed
	g.Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &app)).To(Succeed())
	g.Expect(app.Status.ObservedGeneration).To(Equal(app.Metadata.Generation), "generation the status of the Application %s describes", name)
	return app
}
