package component

import (
	"reflect"
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// SameKind tells whether a and b are of the same kind. Their Go types tell
// it, as the type meta of a typed object read from the API server is empty.
func SameKind(a, b client.Object) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b)
}

// SameName tells whether a and b have the same name.
func SameName(a, b client.Object) bool {
	return a.GetName() == b.GetName()
}

// HasKindOf tells whether one of kinds is the kind of object.
func HasKindOf(kinds []client.Object, object client.Object) bool {
	return slices.ContainsFunc(kinds, func(kind client.Object) bool { return SameKind(kind, object) })
}
