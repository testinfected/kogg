// Package apitest mints the API types for tests, with the mint package: a
// test says only what matters to it, and the recipe fills in the rest. It is
// meant to be dot-imported, next to mint:
//
//	Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed))
package apitest

import (
	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a component.
var (
	// Name is the name of the component.
	Name = mint.NewAttribute[v1alpha1.Component, string]()
	// Ports are the ports the component listens on.
	Ports = mint.NewAttribute[v1alpha1.Component, []v1alpha1.Port]()
	// Image is the container image the component runs.
	Image = mint.NewAttribute[v1alpha1.Component, string]()
	// Replicas is the number of replicas the component asks for.
	Replicas = mint.NewAttribute[v1alpha1.Component, int32]()
	// Env is the environment the component runs with.
	Env = mint.NewAttribute[v1alpha1.Component, []v1alpha1.EnvVar]()
	// Command is the command the component runs.
	Command = mint.NewAttribute[v1alpha1.Component, []string]()
	// Args are the arguments of the command the component runs.
	Args = mint.NewAttribute[v1alpha1.Component, []string]()
	// Probes are how Kubernetes checks the health of the component.
	Probes = mint.NewAttribute[v1alpha1.Component, *v1alpha1.Probes]()
)

// Exposed is the state of a component that listens on a port, so Kogg
// exposes it through a Service.
var Exposed mint.State[v1alpha1.Component] = func(o mint.Order[v1alpha1.Component]) mint.Order[v1alpha1.Component] {
	return o.ThatHas(Ports, []v1alpha1.Port{{Port: 8080}})
}

// AComponent mints a stateless component named web that runs nginx, with
// no ports and its replicas left out, unless told otherwise.
var AComponent = mint.A(func(f *mint.Facts[v1alpha1.Component]) v1alpha1.Component {
	c := v1alpha1.Component{
		Name: f.Get(Name, "web"),
		Type: v1alpha1.ComponentTypeStateless,
		Properties: v1alpha1.StatelessProperties{
			Image:   f.Get(Image, "nginx:1.27"),
			Ports:   f.Get(Ports, nil),
			Env:     f.Get(Env, nil),
			Command: f.Get(Command, nil),
			Args:    f.Get(Args, nil),
			Probes:  f.Get(Probes, nil),
		},
	}
	if f.Given(Replicas) {
		c.Properties.Replicas = new(f.Get(Replicas, 0))
	}
	return c
})
