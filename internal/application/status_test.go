package application

import (
	"errors"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

// shop returns the Application shop at generation 3, with conditions.
func shop(conditions ...meta.Condition) *v1alpha1.Application {
	return Mint(AnApplication.ThatHas(Generation, 3).AndHas(Conditions, conditions))
}

// found returns a reconciliation that found components.
func found(components ...outcome) reconciliation {
	return reconciliation{components: components}
}

func readyComponent(name string) outcome {
	return outcome{report: component.Report{Status: v1alpha1.ComponentStatus{Name: name, Ready: true}}}
}

func notReadyComponent(name string) outcome {
	return outcome{report: component.Report{Status: v1alpha1.ComponentStatus{Name: name}}}
}

// failedComponent returns the outcome of a component whose Deployment failed
// to apply.
func failedComponent(name string, cause error) outcome {
	return failed(Mint(AComponent.ThatHas(Name, name)), &failure{kind: "Deployment", cause: cause})
}

// rollingOutComponent returns the outcome of a component whose rollout is
// under way.
func rollingOutComponent(name string, rollout inspect.Rollout) outcome {
	return outcome{report: component.Report{Status: v1alpha1.ComponentStatus{Name: name}, Rollout: rollout}}
}

// conflictingComponent returns the outcome of a component that a foreign
// resource keeps from being deployed.
func conflictingComponent(name string, with conflict) outcome {
	return conflicted(Mint(AComponent.ThatHas(Name, name)), &with, nil)
}

// denied returns the failed removal of resource, which an admission webhook
// denied.
func denied(resource client.Object) removal {
	return removal{resource: resource, failure: errors.New("admission webhook denied the request")}
}

func TestStatusDescribesTheGenerationOfTheApplication(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(readyComponent("web")))

	g.Expect(s.ObservedGeneration).To(BeEquivalentTo(3))
	g.Expect(s.Conditions).To(HaveExactElements(HaveField("ObservedGeneration", BeEquivalentTo(3))))
}

func TestStatusReportsTheComponents(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(readyComponent("web"), notReadyComponent("mailer")))

	g.Expect(s.Components).To(Equal([]v1alpha1.ComponentStatus{{Name: "web", Ready: true}, {Name: "mailer"}}))
}

func TestApplicationIsReadyWhenAllItsComponentsAre(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(readyComponent("web"), readyComponent("mailer")))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ComponentsReadyReason)),
	)))
}

func TestApplicationIsNotReadyWhileAComponentIsNot(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(notReadyComponent("web"), readyComponent("cache"), notReadyComponent("mailer")))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.ComponentsNotReadyReason)),
		HaveField("Message", Equal("Components not ready: web, mailer")),
	)))
}

func TestApplicationIsNotReadyWhileALeftoverCannotBeRemoved(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), reconciliation{
		components: []outcome{readyComponent("web")},
		removals:   []removal{denied(&core.Service{Name: "api"})},
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.RemoveFailedReason)),
		HaveField("Message", Equal(`All components are ready, but failed to remove Service "api": admission webhook denied the request`)),
	)))
}

func TestApplicationIsReconcilingWhileAComponentRollsOut(t *testing.T) {
	g := NewWithT(t)

	rollout := inspect.Rollout{Updated: 1, Desired: 2}

	s := status(shop(), found(readyComponent("cache"), rollingOutComponent("web", rollout)))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ProgressingReason)),
		HaveField("Message", Equal("Rolling out web ("+rollout.String()+")")),
	)))
}

func TestReconcilingNamesEachComponentThatRollsOutWithItsRollout(t *testing.T) {
	g := NewWithT(t)
	web := inspect.Rollout{Updated: 1, Desired: 2}
	mailer := inspect.Rollout{Updated: 1, Desired: 1, Old: 1}

	s := status(shop(), found(rollingOutComponent("web", web), readyComponent("cache"), rollingOutComponent("mailer", mailer)))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
		HaveField("Message", Equal("Rolling out web ("+web.String()+"), mailer ("+mailer.String()+")")),
	))
}

func TestApplicationIsReconcilingWhileAComponentFailsToApply(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(readyComponent("web"), failedComponent("mailer", errors.New("admission webhook denied the request"))))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ApplyFailedReason)),
		HaveField("Message", Equal("Failed to apply mailer: Deployment: admission webhook denied the request")),
	)))
}

func TestApplyFailureTakesPrecedenceOverRollouts(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(
		rollingOutComponent("web", inspect.Rollout{Updated: 1, Desired: 2}),
		failedComponent("mailer", errors.New("admission webhook denied the request")),
	))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Reason", Equal(v1alpha1.ApplyFailedReason)),
		HaveField("Message", Equal("Failed to apply mailer: Deployment: admission webhook denied the request")),
	)))
}

func TestApplicationIsReconcilingWhileALeftoverCannotBeRemoved(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), reconciliation{
		components: []outcome{readyComponent("web")},
		removals:   []removal{denied(&core.Service{Name: "api"})},
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.RemoveFailedReason)),
		HaveField("Message", Equal(`Failed to remove Service "api": admission webhook denied the request`)),
	)))
}

func TestComponentsNotReadyTakePrecedenceOverAFailedRemoval(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), reconciliation{
		components: []outcome{notReadyComponent("web")},
		removals:   []removal{denied(&core.Service{Name: "api"})},
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Reason", Equal(v1alpha1.ComponentsNotReadyReason)),
		HaveField("Message", Equal("Components not ready: web")),
	)))
	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
		HaveField("Reason", Equal(v1alpha1.RemoveFailedReason)),
	))
}

func TestFailedRemovalTakesPrecedenceOverRollouts(t *testing.T) {
	g := NewWithT(t)
	service := denied(&core.Service{Name: "api"})

	s := status(shop(), reconciliation{
		components: []outcome{rollingOutComponent("web", inspect.Rollout{Updated: 1, Desired: 2})},
		removals:   []removal{service},
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Reason", Equal(v1alpha1.RemoveFailedReason)),
		HaveField("Message", Equal("Failed to remove "+service.Failure())),
	)))
}

func TestConditionsNameEachResourceThatCannotBeRemoved(t *testing.T) {
	g := NewWithT(t)
	deployment := denied(&apps.Deployment{Name: "api"})
	service := denied(&core.Service{Name: "api"})

	s := status(shop(), reconciliation{
		components: []outcome{readyComponent("web")},
		removals:   []removal{deployment, service},
	})

	both := deployment.Failure() + ", " + service.Failure()
	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
		HaveField("Message", Equal("Failed to remove "+both)),
	))
	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(
		HaveField("Message", Equal("All components are ready, but failed to remove "+both)),
	))
}

func TestApplicationIsNoLongerReconcilingOnceEveryComponentHasRolledOut(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.ReconcilingCondition, Status: meta.ConditionTrue})

	s := status(app, found(readyComponent("web")))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(BeNil())
}

func TestApplicationIsNotReadyBecauseOfAConflict(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(notReadyComponent("mailer"), conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}})))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.ResourceConflictReason)),
		HaveField("Message", Equal("Components not ready: mailer, web")),
	)))
}

func TestApplicationIsStalledWhileAComponentHasAConflict(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(readyComponent("cache"), conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}})))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ResourceConflictReason)),
		HaveField("Message", Equal(`Deployment "web" exists and the Application doesn't control it`)),
		HaveField("ObservedGeneration", BeEquivalentTo(3)),
	)))
}

func TestStalledNamesEachResourceInTheWay(t *testing.T) {
	g := NewWithT(t)
	web := conflict{&apps.Deployment{Name: "web"}}
	mailer := conflict{&core.Service{Name: "mailer"}}

	s := status(shop(), found(conflictingComponent("web", web), readyComponent("cache"), conflictingComponent("mailer", mailer)))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).To(HaveValue(
		HaveField("Message", Equal(web.String()+", "+mailer.String())),
	))
}

func TestStalledApplicationIsNotReconciling(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), found(
		rollingOutComponent("cache", inspect.Rollout{Updated: 1, Desired: 2}),
		failedComponent("mailer", errors.New("admission webhook denied the request")),
		conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}}),
	))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).NotTo(BeNil())
	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(BeNil())
}

func TestApplicationIsNoLongerStalledOnceTheConflictIsGone(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.StalledCondition, Status: meta.ConditionTrue})

	s := status(app, found(readyComponent("web")))

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).To(BeNil())
}

func TestReadyKeepsItsTransitionTimeWhileItsStatusHolds(t *testing.T) {
	g := NewWithT(t)
	since := meta.NewTime(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	app := shop(meta.Condition{
		Type:               v1alpha1.ReadyCondition,
		Status:             meta.ConditionTrue,
		LastTransitionTime: since,
	})

	s := status(app, found(readyComponent("web")))

	g.Expect(s.Conditions).To(HaveExactElements(HaveField("LastTransitionTime", Equal(since))))
}

func TestStatusLeavesTheConditionsOfTheApplicationUnchanged(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.ReadyCondition, Status: meta.ConditionTrue})

	status(app, found(notReadyComponent("web")))

	g.Expect(app.Status.Conditions).To(HaveExactElements(HaveField("Status", Equal(meta.ConditionTrue))))
}
