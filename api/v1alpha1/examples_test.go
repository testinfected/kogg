package v1alpha1_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// invalidExamples are the examples that show mistakes. Every other example is
// valid.
var invalidExamples = []string{
	"5-invalid.yaml",
}

func TestValidExamplesAreAccepted(t *testing.T) {
	for _, name := range validExamples(t) {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)

			for _, resource := range resources(t, name) {
				g.Expect(tryOut(t, resource)).To(Succeed(), "%s %s", resource.GetKind(), resource.GetName())
			}
		})
	}
}

func TestInvalidExamplesAreRejected(t *testing.T) {
	for _, name := range invalidExamples {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)

			for _, resource := range resources(t, name) {
				g.Expect(tryOut(t, resource)).To(MatchError(apierrors.IsInvalid, "IsInvalid"), "%s %s", resource.GetKind(), resource.GetName())
			}
		})
	}
}

// examplesDir is the folder of the examples, from this package.
var examplesDir = filepath.Join("..", "..", "examples")

// validExamples returns the names of the examples without mistakes.
func validExamples(t *testing.T) []string {
	t.Helper()
	g := NewWithT(t)
	files, err := filepath.Glob(filepath.Join(examplesDir, "*.yaml"))
	g.Expect(err).NotTo(HaveOccurred())
	var names []string
	for _, file := range files {
		if name := filepath.Base(file); !isInvalid(name) {
			names = append(names, name)
		}
	}
	g.Expect(names).NotTo(BeEmpty(), "valid examples in %s", examplesDir)
	return names
}

// isInvalid tells whether the example of that name shows mistakes.
func isInvalid(name string) bool {
	return slices.Contains(invalidExamples, name)
}

// resources reads the resources of an example, one per YAML document.
func resources(t *testing.T, name string) []*unstructured.Unstructured {
	t.Helper()
	g := NewWithT(t)
	content, err := os.ReadFile(filepath.Join(examplesDir, name))
	g.Expect(err).NotTo(HaveOccurred())
	documents := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(content), len(content))
	var result []*unstructured.Unstructured
	for {
		var resource unstructured.Unstructured
		err := documents.Decode(&resource)
		if errors.Is(err, io.EOF) {
			g.Expect(result).NotTo(BeEmpty(), "resources in %s", name)
			return result
		}
		g.Expect(err).NotTo(HaveOccurred())
		result = append(result, &resource)
	}
}

// tryOut sends the resource to the API server, which checks it as kubectl
// apply would, without creating it.
func tryOut(t *testing.T, resource *unstructured.Unstructured) error {
	t.Helper()
	resource.SetNamespace("default")
	return create(t, resource, client.DryRunAll)
}
