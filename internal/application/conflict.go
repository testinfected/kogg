package application

import "fmt"

// conflict is a foreign resource that has the name of one a component
// needs, which keeps the component from being deployed.
type conflict struct {
	kind string
	name string
}

// String says which resource is in the way, such as "Deployment "web"
// exists and the Application doesn't control it".
func (c conflict) String() string {
	return fmt.Sprintf("%s %q exists and the Application doesn't control it", c.kind, c.name)
}
