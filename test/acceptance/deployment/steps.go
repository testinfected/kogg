//go:build acceptance

// Package deployment holds the acceptance steps on the Deployments Kogg
// creates.
package deployment

import (
	"context"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// Steps are the steps on Deployments.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the Deployment "([^"]*)" created without Kogg, running "([^"]*)"$`, s.createForeign)
	sc.Step(`^the Deployment "([^"]*)" is deleted$`, s.delete)
	sc.Step(`^someone changes the image of the Deployment "([^"]*)" to "([^"]*)"$`, s.changeImage)
	sc.Step(`^the Deployments are:$`, s.expectDeployments)
	sc.Step(`^there are no Deployments$`, s.expectNoDeployments)
	sc.Step(`^the container of the Deployment "([^"]*)" has the environment:$`, s.expectEnvironment)
	sc.Step(`^the container of the Deployment "([^"]*)" has the ports:$`, s.expectPorts)
	sc.Step(`^the container of the Deployment "([^"]*)" has the resources:$`, s.expectResources)
	sc.Step(`^the container of the Deployment "([^"]*)" has no requests and no limits$`, s.expectNoResources)
	sc.Step(`^the container of the Deployment "([^"]*)" has a readiness probe that checks "([^"]*)"$`, s.expectReadinessProbe)
}

// createForeign creates a Deployment as someone else than Kogg would,
// with labels of their own and no owner.
func (s Steps) createForeign(ctx context.Context, name, image string) error {
	labels := map[string]string{"app": name}
	deployment := &apps.Deployment{
		Name:      name,
		Namespace: s.Namespace,
		Spec: apps.DeploymentSpec{
			Selector: &meta.LabelSelector{MatchLabels: labels},
			Template: core.PodTemplateSpec{
				Labels: labels,
				Spec:   core.PodSpec{Containers: []core.Container{{Name: name, Image: image}}},
			},
		},
	}
	return s.Client.Create(ctx, deployment)
}

// delete deletes the Deployment.
func (s Steps) delete(ctx context.Context, name string) error {
	return s.Client.Delete(ctx, &apps.Deployment{Name: name, Namespace: s.Namespace})
}

// changeImage changes the image of the container of the Deployment, as
// kubectl set image does.
func (s Steps) changeImage(ctx context.Context, name, image string) error {
	var deployment apps.Deployment
	if err := s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment); err != nil {
		return err
	}
	read := deployment.DeepCopy()
	deployment.Spec.Template.Spec.Containers[0].Image = image
	return s.Client.Patch(ctx, &deployment, client.StrategicMergeFrom(read))
}

// expectDeployments checks that the Deployments of the scenario's namespace
// are those of the table, on the columns it has, and stay so.
func (s Steps) expectDeployments(ctx context.Context, table *godog.Table) error {
	expectations, err := newDeploymentExpectations(table)
	if err != nil {
		return err
	}
	return harness.Settles(func(g Gomega) {
		var list apps.DeploymentList
		g.Expect(s.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
		g.Expect(expectations.Of(list.Items)).To(ConsistOf(expectations.Expected()))
	})
}

// expectNoDeployments checks that the scenario's namespace has no
// Deployment, once those of a deleted Application are gone, and that it
// stays so.
func (s Steps) expectNoDeployments(ctx context.Context) error {
	return harness.Settles(func(g Gomega) {
		var list apps.DeploymentList
		g.Expect(s.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
		var names []string
		for _, deployment := range list.Items {
			names = append(names, deployment.Name)
		}
		g.Expect(names).To(BeEmpty(), "names of the Deployments")
	})
}

// expectEnvironment checks that the container of a Deployment has exactly
// the environment variables of the table, with their name and value.
func (s Steps) expectEnvironment(ctx context.Context, name string, table *godog.Table) error {
	expectations, err := newEnvironmentExpectations(table)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment)).To(Succeed())
		g.Expect(expectations.Of(container(deployment).Env)).To(ConsistOf(expectations.Expected()))
	})
}

// expectResources checks that the container of a Deployment has exactly the
// requests and the limits of the table: one row for each, one column for each
// resource, and an empty cell for a resource it doesn't set.
func (s Steps) expectResources(ctx context.Context, name string, table *godog.Table) error {
	want, err := harness.ReadCrossTable(table)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment)).To(Succeed())
		got := allowances(container(deployment))
		g.Expect(got).To(Equal(want))
	})
}

// expectNoResources checks that the container of a Deployment has neither
// requests nor limits.
func (s Steps) expectNoResources(ctx context.Context, name string) error {
	return harness.Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment)).To(Succeed())
		g.Expect(allowances(container(deployment))).To(BeEmpty(), "requests and limits of the container")
	})
}

// expectPorts checks that the container of a Deployment listens on exactly
// the ports of the table.
func (s Steps) expectPorts(ctx context.Context, name string, table *godog.Table) error {
	expectations, err := newPortExpectations(table)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment)).To(Succeed())
		g.Expect(expectations.Of(container(deployment).Ports)).To(ConsistOf(expectations.Expected()))
	})
}

// expectReadinessProbe checks that the container of a Deployment has a
// readiness probe that makes the check: http, tcp or command.
func (s Steps) expectReadinessProbe(ctx context.Context, name, check string) error {
	return harness.Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &deployment)).To(Succeed())
		probe := container(deployment).ReadinessProbe
		g.Expect(probe).NotTo(BeNil(), "readiness probe of the Deployment %s", name)
		g.Expect(checkOf(probe)).To(Equal(check), "check of the readiness probe of the Deployment %s", name)
	})
}
