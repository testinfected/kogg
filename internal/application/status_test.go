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

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// shop returns the Application shop at generation 3, with conditions.
func shop(conditions ...meta.Condition) *v1alpha1.Application {
	return &v1alpha1.Application{
		Name:       "shop",
		Generation: 3,
		Status:     v1alpha1.ApplicationStatus{Conditions: conditions},
	}
}

func readyComponent(name string) component {
	return component{status: v1alpha1.ComponentStatus{Name: name, Ready: true}}
}

func notReadyComponent(name string) component {
	return component{status: v1alpha1.ComponentStatus{Name: name}}
}

// failedComponent returns a component whose Deployment failed to apply.
func failedComponent(name string, cause error) component {
	return component{status: v1alpha1.ComponentStatus{Name: name}, failure: &failure{kind: "Deployment", cause: cause}}
}

// rollingOutComponent returns a component whose rollout is under way.
func rollingOutComponent(name string, rollout stateless.Rollout) component {
	return component{status: v1alpha1.ComponentStatus{Name: name}, rollout: rollout}
}

// conflictingComponent returns a component that a foreign resource keeps
// from being deployed.
func conflictingComponent(name string, with conflict) component {
	return component{status: v1alpha1.ComponentStatus{Name: name}, conflict: &with}
}

func TestStatusDescribesTheGenerationOfTheApplication(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{readyComponent("web")})

	g.Expect(s.ObservedGeneration).To(BeEquivalentTo(3))
	g.Expect(s.Conditions).To(HaveExactElements(HaveField("ObservedGeneration", BeEquivalentTo(3))))
}

func TestStatusReportsTheComponents(t *testing.T) {
	g := NewWithT(t)
	components := []component{readyComponent("web"), notReadyComponent("mailer")}

	s := status(shop(), components)

	g.Expect(s.Components).To(Equal([]v1alpha1.ComponentStatus{{Name: "web", Ready: true}, {Name: "mailer"}}))
}

func TestApplicationIsReadyWhenAllItsComponentsAre(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{readyComponent("web"), readyComponent("mailer")})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ComponentsReadyReason)),
	)))
}

func TestApplicationIsNotReadyWhileAComponentIsNot(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{notReadyComponent("web"), readyComponent("cache"), notReadyComponent("mailer")})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.ComponentsNotReadyReason)),
		HaveField("Message", Equal("Components not ready: web, mailer")),
	)))
}

func TestApplicationIsReconcilingWhileAComponentRollsOut(t *testing.T) {
	g := NewWithT(t)

	rollout := stateless.Rollout{Updated: 1, Desired: 2}

	s := status(shop(), []component{readyComponent("cache"), rollingOutComponent("web", rollout)})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ProgressingReason)),
		HaveField("Message", Equal("Rolling out web ("+rollout.String()+")")),
	)))
}

func TestReconcilingNamesEachComponentThatRollsOutWithItsRollout(t *testing.T) {
	g := NewWithT(t)
	web := stateless.Rollout{Updated: 1, Desired: 2}
	mailer := stateless.Rollout{Updated: 1, Desired: 1, Old: 1}

	s := status(shop(), []component{rollingOutComponent("web", web), readyComponent("cache"), rollingOutComponent("mailer", mailer)})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
		HaveField("Message", Equal("Rolling out web ("+web.String()+"), mailer ("+mailer.String()+")")),
	))
}

func TestApplicationIsReconcilingWhileAComponentFailsToApply(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{readyComponent("web"), failedComponent("mailer", errors.New("admission webhook denied the request"))})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ApplyFailedReason)),
		HaveField("Message", Equal("Failed to apply mailer: Deployment: admission webhook denied the request")),
	)))
}

func TestApplyFailureTakesPrecedenceOverRollouts(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{
		rollingOutComponent("web", stateless.Rollout{Updated: 1, Desired: 2}),
		failedComponent("mailer", errors.New("admission webhook denied the request")),
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
		HaveField("Reason", Equal(v1alpha1.ApplyFailedReason)),
		HaveField("Message", Equal("Failed to apply mailer: Deployment: admission webhook denied the request")),
	)))
}

func TestApplicationIsNoLongerReconcilingOnceEveryComponentHasRolledOut(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.ReconcilingCondition, Status: meta.ConditionTrue})

	s := status(app, []component{readyComponent("web")})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(BeNil())
}

func TestApplicationIsNotReadyBecauseOfAConflict(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{notReadyComponent("mailer"), conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}})})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.ResourceConflictReason)),
		HaveField("Message", Equal("Components not ready: mailer, web")),
	)))
}

func TestApplicationIsStalledWhileAComponentHasAConflict(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{readyComponent("cache"), conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}})})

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

	s := status(shop(), []component{conflictingComponent("web", web), readyComponent("cache"), conflictingComponent("mailer", mailer)})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).To(HaveValue(
		HaveField("Message", Equal(web.String()+", "+mailer.String())),
	))
}

func TestStalledApplicationIsNotReconciling(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []component{
		rollingOutComponent("cache", stateless.Rollout{Updated: 1, Desired: 2}),
		failedComponent("mailer", errors.New("admission webhook denied the request")),
		conflictingComponent("web", conflict{&apps.Deployment{Name: "web"}}),
	})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.StalledCondition)).NotTo(BeNil())
	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReconcilingCondition)).To(BeNil())
}

func TestApplicationIsNoLongerStalledOnceTheConflictIsGone(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.StalledCondition, Status: meta.ConditionTrue})

	s := status(app, []component{readyComponent("web")})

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

	s := status(app, []component{readyComponent("web")})

	g.Expect(s.Conditions).To(HaveExactElements(HaveField("LastTransitionTime", Equal(since))))
}

func TestStatusLeavesTheConditionsOfTheApplicationUnchanged(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.ReadyCondition, Status: meta.ConditionTrue})

	status(app, []component{notReadyComponent("web")})

	g.Expect(app.Status.Conditions).To(HaveExactElements(HaveField("Status", Equal(meta.ConditionTrue))))
}
