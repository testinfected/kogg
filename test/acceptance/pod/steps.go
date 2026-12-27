//go:build acceptance

// Package pod holds the acceptance steps run from a pod of the scenario's
// namespace, as another component would.
package pod

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// curlImage is the image of the pod that calls a component. `just
// test-images` loads it into the cluster, pinned by digest.
const curlImage = "docker.io/curlimages/curl:8.24.0"

// Steps are the steps run from a pod.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^a pod in the namespace gets an answer from "([^"]*)"$`, s.expectAnyAnswer)
	sc.Step(`^a pod in the namespace gets the answer "([^"]*)" from "([^"]*)"$`, s.expectAnswer)
	sc.Step(`^the container of the component "([^"]*)" is restarted$`, s.expectRestarted)
}

// expectRestarted checks that Kubernetes restarts the container of a
// component, in each of its pods.
func (s Steps) expectRestarted(ctx context.Context, component string) error {
	return harness.Eventually(func(g Gomega) {
		restarts := restartsOf(s.podsOf(ctx, g, component))
		g.Expect(restarts).NotTo(BeEmpty(), "containers of the component %s", component)
		g.Expect(restarts).To(HaveEach(BeNumerically(">", 0)), "restarts of the component %s", component)
	})
}

// restartsOf returns how many times each container of pods was restarted, by
// pod and container name.
func restartsOf(pods []core.Pod) map[string]int32 {
	restarts := map[string]int32{}
	for _, pod := range pods {
		for _, container := range pod.Status.ContainerStatuses {
			restarts[pod.Name+"/"+container.Name] = container.RestartCount
		}
	}
	return restarts
}

// podsOf returns the pods of a component.
func (s Steps) podsOf(ctx context.Context, g Gomega, component string) []core.Pod {
	var pods core.PodList
	g.Expect(s.Client.List(ctx, &pods, client.InNamespace(s.Namespace),
		client.MatchingLabels{"kogg.io/component": component})).To(Succeed())
	return pods.Items
}

// expectAnyAnswer checks that a pod of the scenario's namespace gets a
// successful answer from url, whatever it says.
func (s Steps) expectAnyAnswer(ctx context.Context, url string) error {
	return s.call(ctx, s.curl(url), url)
}

// expectAnswer checks that a pod of the scenario's namespace gets a
// successful answer from url, and that it says text.
func (s Steps) expectAnswer(ctx context.Context, text, url string) error {
	pod := s.curl(url)
	if err := s.call(ctx, pod, url); err != nil {
		return err
	}
	return harness.Check(func(g Gomega) {
		g.Expect(answer(pod)).To(Equal(text), "answer from %s", url)
	})
}

// call runs pod, which calls url, and waits until it gets a successful
// answer.
func (s Steps) call(ctx context.Context, pod *core.Pod, url string) error {
	if err := s.Client.Create(ctx, pod); err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		g.Expect(s.Client.Get(ctx, client.ObjectKeyFromObject(pod), pod)).To(Succeed())
		if pod.Status.Phase == core.PodFailed {
			StopTrying(fmt.Sprintf("curl %s failed:\n%s", url, s.logs(ctx, pod))).Now()
		}
		g.Expect(pod.Status.Phase).To(Equal(core.PodSucceeded), "phase of the pod %s", pod.Name)
	})
}

// answer returns what a pod that ran curl got, without the line break it may
// end with.
func answer(pod *core.Pod) string {
	return strings.TrimSpace(pod.Status.ContainerStatuses[0].State.Terminated.Message)
}

// curl returns a pod that runs curl once against url.
func (s Steps) curl(url string) *core.Pod {
	return &core.Pod{
		Name:      "curl-" + rand.String(5),
		Namespace: s.Namespace,
		Spec: core.PodSpec{
			RestartPolicy: core.RestartPolicyNever,
			Containers: []core.Container{{
				Name:    "curl",
				Image:   curlImage,
				Command: []string{"curl"},
				Args:    curlArgs(url),
				SecurityContext: &core.SecurityContext{
					AllowPrivilegeEscalation: new(false),
					RunAsNonRoot:             new(true),
					// The image's user, curl_user, by number: Kubernetes
					// can't check that a named user isn't root
					RunAsUser:      new(int64(100)),
					Capabilities:   &core.Capabilities{Drop: []core.Capability{"ALL"}},
					SeccompProfile: &core.SeccompProfile{Type: core.SeccompProfileTypeRuntimeDefault},
				},
			}},
		},
	}
}

// curlArgs returns the arguments of curl, to call url once the component
// answers, within the time a step waits.
func curlArgs(url string) []string {
	return []string{
		"--fail", "--silent", "--show-error", // an HTTP error fails; only errors are printed
		"--output", core.TerminationMessagePathDefault, // the answer ends up in the pod's status, apart from the errors in its logs
		"--max-time", "3", // each attempt
		"--retry", "20", "--retry-delay", "1", "--retry-all-errors", // until the component is ready
		"--retry-max-time", "20", // well within the step's wait
		url,
	}
}

// logs returns the logs of a pod, or why they can't be read.
func (s Steps) logs(ctx context.Context, pod *core.Pod) string {
	logs, err := s.Clientset.CoreV1().Pods(pod.Namespace).
		GetLogs(pod.Name, &core.PodLogOptions{}).DoRaw(ctx)
	if err != nil {
		return err.Error()
	}
	return string(logs)
}
