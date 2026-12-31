package apitest

import (
	"github.com/onsi/gomega/format"

	"github.com/testinfected/kogg/internal/component"
)

// A failed assertion shows a resource of a component as its kind and its
// name, in every test that imports this package. Gomega would otherwise print
// each field of the Kubernetes object, set or not.
func init() {
	format.RegisterCustomFormatter(func(value any) (string, bool) {
		resource, ok := value.(component.Resource)
		if !ok {
			return "", false
		}
		return resource.String(), true
	})
}
