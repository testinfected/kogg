//go:build acceptance

// Package application holds the acceptance steps on Applications: what the
// application developer applies.
package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// Resource is the resource of Applications, read and written as plain YAML.
var Resource = schema.GroupVersionResource{Group: "kogg.io", Version: "v1alpha1", Resource: "applications"}

// applicationDeveloper is the field manager of what the application
// developer applies.
const applicationDeveloper = "application-developer"

// rejectedStep checks that the API server rejected the last Application
// applied. Any other step after a rejection fails with it.
var rejectedStep = regexp.MustCompile(`^the Application is rejected with a message containing "([^"]*)"$`)

// Steps are the steps on Applications.
type Steps struct {
	*harness.Scenario
	// rejection is why the API server rejected the last Application
	// applied, until a step checks it.
	rejection *error
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	s.rejection = new(error)
	sc.Step(`^the application developer applies the Application:$`, s.applyDocument)
	sc.Step(`^the application developer applied the Application:$`, s.appliedDocument)
	sc.Step(`^the application developer applies the Application "([^"]*)" with the components:$`, s.applyComponents)
	sc.Step(`^the application developer applied the Application "([^"]*)" with the components:$`, s.appliedComponents)
	sc.Step(rejectedStep, s.expectRejection)
	sc.Step(`^the application developer deletes the Application "([^"]*)"$`, s.delete(meta.DeletePropagationBackground))
	sc.Step(`^the application developer deletes the Application "([^"]*)", waiting for its resources to go$`, s.delete(meta.DeletePropagationForeground))
	sc.Step(`^the Application "([^"]*)" is gone$`, s.expectGone)
	s.registerStatus(sc)
	s.registerListing(sc)
	sc.StepContext().Before(s.failOnRejection)
	sc.After(s.failOnUncheckedRejection)
}

// delete returns a step that deletes an Application, and its resources as
// propagation says: in the background, as `kubectl delete` does, or in the
// foreground, as its option `--cascade=foreground` does. The Application then
// goes last.
func (s Steps) delete(propagation meta.DeletionPropagation) func(context.Context, string) error {
	return func(ctx context.Context, name string) error {
		return s.Dynamic.Resource(Resource).Namespace(s.Namespace).
			Delete(ctx, name, meta.DeleteOptions{PropagationPolicy: &propagation})
	}
}

// expectGone waits until the Application doesn't exist any more.
func (s Steps) expectGone(ctx context.Context, name string) error {
	return harness.Eventually(func(g Gomega) {
		_, err := s.Dynamic.Resource(Resource).Namespace(s.Namespace).Get(ctx, name, meta.GetOptions{})
		g.Expect(err).To(MatchError(apierrors.IsNotFound, "NotFound"), "reading the Application %q", name)
	})
}

// expectRejection checks that the last Application applied was rejected,
// with a message containing text.
func (s Steps) expectRejection(text string) error {
	rejection := *s.rejection
	*s.rejection = nil
	if rejection == nil {
		return errors.New("the Application was accepted")
	}
	if !strings.Contains(rejection.Error(), text) {
		return fmt.Errorf("the rejection doesn't mention %q: %w", text, rejection)
	}
	return nil
}

// failOnRejection fails a step that follows a rejected Application, unless
// it checks the rejection, so the step fails with its reason at once.
func (s Steps) failOnRejection(ctx context.Context, st *godog.Step) (context.Context, error) {
	if rejectedStep.MatchString(st.Text) {
		return ctx, nil
	}
	return ctx, s.rejected()
}

// failOnUncheckedRejection fails a scenario that ends with a rejection no
// step checked. A scenario that already failed keeps its own error.
func (s Steps) failOnUncheckedRejection(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
	if err != nil {
		return ctx, nil
	}
	return ctx, s.rejected()
}

// rejected returns the rejection of the last Application applied, unless it
// was accepted or a step checked the rejection.
func (s Steps) rejected() error {
	if *s.rejection == nil {
		return nil
	}
	return fmt.Errorf("the Application was rejected: %w", *s.rejection)
}

// applyDocument applies the Application of a YAML document.
func (s Steps) applyDocument(ctx context.Context, doc *godog.DocString) error {
	app, err := readDocument(doc)
	if err != nil {
		return err
	}
	return s.apply(ctx, app.GetName(), app.Object)
}

// appliedDocument applies the Application of a YAML document, and waits
// until it is in place.
func (s Steps) appliedDocument(ctx context.Context, doc *godog.DocString) error {
	if err := s.applyDocument(ctx, doc); err != nil {
		return err
	}
	app, err := readDocument(doc)
	if err != nil {
		return err
	}
	return s.expectInPlace(ctx, app.GetName(), componentNames(app))
}

// readDocument reads the Application of a YAML document.
func readDocument(doc *godog.DocString) (*unstructured.Unstructured, error) {
	var app unstructured.Unstructured
	if err := yaml.Unmarshal([]byte(doc.Content), &app.Object); err != nil {
		return nil, fmt.Errorf("the Application isn't valid YAML: %w", err)
	}
	return &app, nil
}

// componentNames returns the names of the components of an Application.
func componentNames(app *unstructured.Unstructured) []string {
	var names []string
	components, _, _ := unstructured.NestedSlice(app.Object, "spec", "components")
	for _, c := range components {
		component, _ := c.(map[string]any)
		name, _ := component["name"].(string)
		names = append(names, name)
	}
	return names
}

// applyComponents applies an Application with the components of a table.
func (s Steps) applyComponents(ctx context.Context, name string, table *godog.Table) error {
	inputs, err := newInputs(table)
	if err != nil {
		return err
	}
	components, err := inputs.components()
	if err != nil {
		return err
	}
	return s.apply(ctx, name, map[string]any{
		"apiVersion": Resource.GroupVersion().String(),
		"kind":       "Application",
		"metadata":   map[string]any{"name": name},
		"spec":       map[string]any{"components": components},
	})
}

// appliedComponents applies an Application with the components of a table,
// and waits until it is in place.
func (s Steps) appliedComponents(ctx context.Context, name string, table *godog.Table) error {
	if err := s.applyComponents(ctx, name, table); err != nil {
		return err
	}
	inputs, err := newInputs(table)
	if err != nil {
		return err
	}
	return s.expectInPlace(ctx, name, inputs.names())
}

// expectInPlace checks that the last Application applied was accepted, and
// waits until Kogg has reconciled it: each of its components has its
// Deployment, controlled by the Application. A scenario then starts from
// there.
func (s Steps) expectInPlace(ctx context.Context, name string, components []string) error {
	if err := s.rejected(); err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		for _, component := range components {
			var deployment apps.Deployment
			g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: component}, &deployment)).To(Succeed())
			g.Expect(harness.Owner(&deployment)).To(Equal("Application/"+name), "owner of the Deployment %s", component)
		}
	})
}

// apply applies an Application in the scenario's namespace, as
// `kubectl apply --server-side` does: with server-side apply and strict field
// validation.
func (s Steps) apply(ctx context.Context, name string, app map[string]any) error {
	data, err := json.Marshal(app)
	if err != nil {
		return err
	}
	_, err = s.Dynamic.Resource(Resource).Namespace(s.Namespace).
		Patch(ctx, name, types.ApplyPatchType, data, meta.PatchOptions{
			FieldManager:    applicationDeveloper,
			FieldValidation: meta.FieldValidationStrict,
			Force:           new(true),
		})
	var status apierrors.APIStatus
	if errors.As(err, &status) {
		// The API server answered: a step checks the rejection, or fails
		// with it
		*s.rejection = err
		return nil
	}
	return err
}
