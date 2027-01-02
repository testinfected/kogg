package application

import (
	"fmt"
	"reflect"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/internal/component"
)

// checkKinds fails when one of resources, which componentType rendered, is of
// a kind the type doesn't declare. Kogg would neither watch it nor find it
// among the leftovers.
func checkKinds(componentType component.Type, resources []component.Resource) error {
	for _, resource := range resources {
		if !component.HasKindOf(componentType.Kinds(), resource.Object()) {
			return fmt.Errorf("its type renders a %s, a kind it doesn't declare", kindOf(resource.Object()))
		}
	}
	return nil
}

// kindOf returns the kind of resource, such as Deployment: the name of its Go
// type.
func kindOf(resource client.Object) string {
	return reflect.TypeOf(resource).Elem().Name()
}
