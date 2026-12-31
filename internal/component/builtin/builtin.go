// Package builtin finds the types of components built into Kogg.
package builtin

import (
	"fmt"
	"maps"
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// types are the types built into Kogg, by their name in an Application.
var types = map[v1alpha1.ComponentType]component.Type{
	v1alpha1.ComponentTypeStateless: stateless.Type{},
}

// Kinds returns an empty object of each kind a component may be made of,
// whatever its type. Their order is always the same: that of the names of
// the types.
func Kinds() []client.Object {
	var kinds []client.Object
	for _, name := range slices.Sorted(maps.Keys(types)) {
		kinds = append(kinds, types[name].Kinds()...)
	}
	return kinds
}

// TypeOf returns the type of component c. A type Kogg doesn't know is an
// error: the API server refuses one, but it may have been stored by a newer
// version of Kogg.
func TypeOf(c v1alpha1.Component) (component.Type, error) {
	found, known := types[c.Type]
	if !known {
		return nil, fmt.Errorf("unknown type %q", c.Type)
	}
	return found, nil
}
