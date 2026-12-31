// Package builtin finds the types of components built into Kogg.
package builtin

import (
	"fmt"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// TypeOf returns the type of component c. A type Kogg doesn't know is an
// error: the API server refuses one, but it may have been stored by a newer
// version of Kogg.
func TypeOf(c v1alpha1.Component) (component.Type, error) {
	switch c.Type {
	case v1alpha1.ComponentTypeStateless:
		return stateless.Type{}, nil
	default:
		return nil, fmt.Errorf("unknown type %q", c.Type)
	}
}
