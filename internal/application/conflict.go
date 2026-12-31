package application

import (
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// conflict is a foreign resource that has the name of one a component
// renders, which keeps the component from being deployed.
type conflict struct {
	resource client.Object
}

// String says which resource is in the way, such as "Deployment "web"
// exists and the Application doesn't control it".
func (c conflict) String() string {
	return fmt.Sprintf("%s %q exists and the Application doesn't control it", kindOf(c.resource), c.resource.GetName())
}
