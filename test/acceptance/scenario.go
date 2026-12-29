//go:build acceptance

package acceptance

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cucumber/godog"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/kogg/test/acceptance/application"
	"github.com/testinfected/kogg/test/acceptance/configuration"
	"github.com/testinfected/kogg/test/acceptance/deployment"
	"github.com/testinfected/kogg/test/acceptance/harness"
	"github.com/testinfected/kogg/test/acceptance/namespace"
	"github.com/testinfected/kogg/test/acceptance/pod"
	"github.com/testinfected/kogg/test/acceptance/resource"
	"github.com/testinfected/kogg/test/acceptance/service"
)

// managerNamespace is where Kogg's manager runs.
const managerNamespace = "kogg-system"

// scenario runs one scenario: it creates its namespace, registers the steps
// of each domain concept, and cleans up after it.
type scenario struct {
	*harness.Scenario
}

func newScenario(c *harness.Cluster) scenario {
	return scenario{&harness.Scenario{Cluster: c}}
}

func (s scenario) register(sc *godog.ScenarioContext) {
	sc.Before(s.createNamespace)
	sc.After(s.cleanUp)

	application.Steps{Scenario: s.Scenario}.Register(sc)
	configuration.Steps{Scenario: s.Scenario}.Register(sc)
	deployment.Steps{Scenario: s.Scenario}.Register(sc)
	service.Steps{Scenario: s.Scenario}.Register(sc)
	resource.Steps{Scenario: s.Scenario}.Register(sc)
	pod.Steps{Scenario: s.Scenario}.Register(sc)
	namespace.Steps{Scenario: s.Scenario}.Register(sc)
}

// createNamespace gives the scenario a namespace of its own.
func (s scenario) createNamespace(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
	s.Namespace = "kogg-scenario-" + rand.String(6)
	ns := &core.Namespace{Name: s.Namespace}
	return ctx, s.Client.Create(ctx, ns)
}

// cleanUp deletes the scenario's namespace. When the scenario failed, it
// first logs what the namespace holds, and keeps the namespace if
// KEEP_NAMESPACE is set. It logs to the test of the scenario: what is
// printed could pass for the output of another one, running at the same
// time, and be hidden with it.
func (s scenario) cleanUp(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
	if err != nil {
		t := godog.T(ctx)
		t.Log(s.dump(ctx, sc.Name))
		if os.Getenv("KEEP_NAMESPACE") != "" {
			t.Logf("Kept namespace %s of scenario %q", s.Namespace, sc.Name)
			return ctx, nil
		}
	}
	ns := &core.Namespace{Name: s.Namespace}
	return ctx, s.Client.Delete(ctx, ns)
}

// dump returns the Applications, events and Deployments of the scenario's
// namespace, and what the manager logged about it: other scenarios run at
// the same time.
func (s scenario) dump(ctx context.Context, name string) string {
	var w strings.Builder
	fmt.Fprintf(&w, "\n=== Scenario %q failed, in namespace %s\n", name, s.Namespace)

	found, err := s.Dynamic.Resource(application.Resource).Namespace(s.Namespace).List(ctx, meta.ListOptions{})
	if err == nil {
		for _, app := range found.Items {
			unstructured.RemoveNestedField(app.Object, "metadata", "managedFields")
		}
	}
	section(&w, "Applications", found, err)

	events, err := s.Clientset.CoreV1().Events(s.Namespace).List(ctx, meta.ListOptions{})
	fmt.Fprintln(&w, "--- Events")
	if err != nil {
		fmt.Fprintln(&w, err)
	} else {
		for _, e := range events.Items {
			fmt.Fprintf(&w, "%s %s %s/%s: %s\n", e.Type, e.Reason, e.InvolvedObject.Kind, e.InvolvedObject.Name, e.Message)
		}
	}

	deployments, err := s.Clientset.AppsV1().Deployments(s.Namespace).List(ctx, meta.ListOptions{})
	if err == nil {
		for i := range deployments.Items {
			deployments.Items[i].ManagedFields = nil
		}
	}
	section(&w, "Deployments", deployments, err)

	fmt.Fprintln(&w, "--- Manager logs")
	pods, err := s.Clientset.CoreV1().Pods(managerNamespace).List(ctx, meta.ListOptions{LabelSelector: "app.kubernetes.io/component=manager"})
	if err != nil {
		fmt.Fprintln(&w, err)
		return w.String()
	}
	for _, pod := range pods.Items {
		logs, err := s.Clientset.CoreV1().Pods(managerNamespace).GetLogs(pod.Name, &core.PodLogOptions{}).DoRaw(ctx)
		if err != nil {
			fmt.Fprintln(&w, err)
			continue
		}
		fmt.Fprintf(&w, "%s:\n%s\n", pod.Name, linesAbout(s.Namespace, string(logs)))
	}
	return w.String()
}

// linesAbout returns the lines of logs that mention namespace.
func linesAbout(namespace, logs string) string {
	var lines strings.Builder
	for line := range strings.Lines(logs) {
		if strings.Contains(line, namespace) {
			lines.WriteString(line)
		}
	}
	return lines.String()
}

func section(w *strings.Builder, title string, obj any, err error) {
	fmt.Fprintf(w, "--- %s\n", title)
	if err != nil {
		fmt.Fprintln(w, err)
		return
	}
	out, err := yaml.Marshal(obj)
	if err != nil {
		fmt.Fprintln(w, err)
		return
	}
	fmt.Fprintln(w, string(out))
}
