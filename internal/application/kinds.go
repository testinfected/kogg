package application

import (
	"fmt"
	"reflect"
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/internal/component"
)

// checkKinds fails when one of resources, which componentType rendered, is of
// a kind the type doesn't declare. Kogg would neither watch it nor find it
// among the leftovers.
func checkKinds(componentType component.Type, resources []component.Resource) error {
	for _, resource := range resources {
		if !declares(componentType, resource.Object()) {
			return fmt.Errorf("its type renders a %s, a kind it doesn't declare", kindOf(resource.Object()))
		}
	}
	return nil
}

// declares tells whether componentType declares the kind of resource.
func declares(componentType component.Type, resource client.Object) bool {
	return slices.ContainsFunc(componentType.Kinds(), func(kind client.Object) bool { return sameKind(kind, resource) })
}

// sameKind tells whether a and b are of the same kind. Their Go types tell
// it, as the type meta of a typed object read from the API server is empty.
func sameKind(a, b client.Object) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b)
}

// sameName tells whether a and b have the same name.
func sameName(a, b client.Object) bool {
	return a.GetName() == b.GetName()
}

// kindOf returns the kind of resource, such as Deployment: the name of its Go
// type.
func kindOf(resource client.Object) string {
	return reflect.TypeOf(resource).Elem().Name()
}
