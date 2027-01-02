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
	// Type is the type of the component.
	Type = mint.NewAttribute[v1alpha1.Component, v1alpha1.ComponentType]()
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
	// Resources are the CPU and the memory of the component.
	Resources = mint.NewAttribute[v1alpha1.Component, *v1alpha1.Resources]()
	// Volumes are the volumes of each replica of the component, such as
	// mint.AListOf(AVolume).
	Volumes = mint.NewAttribute[v1alpha1.Component, mint.Order[[]v1alpha1.Volume]]()
)

// Exposed is the state of a component that listens on a port, so Kogg
// exposes it through a Service.
var Exposed mint.State[v1alpha1.Component] = func(o mint.Order[v1alpha1.Component]) mint.Order[v1alpha1.Component] {
	return o.ThatHas(Ports, []v1alpha1.Port{{Port: 8080}})
}

// FullySet is the state of a component with every setting a stateless
// component has, some written in a form Kubernetes stores differently: a CPU
// of 0.5 is 500m, a period of 1m is 60 seconds.
var FullySet mint.State[v1alpha1.Component] = func(o mint.Order[v1alpha1.Component]) mint.Order[v1alpha1.Component] {
	return o.ThatHas(Command, []string{"nginx"}).
		AndHas(Args, []string{"-g", "daemon off;"}).
		AndHas(Ports, []v1alpha1.Port{{Port: 80, Name: "http"}}).
		AndHas(Env, []v1alpha1.EnvVar{
			{Name: "GREETING", Value: new("hello")},
			{Name: "PASSWORD", From: &v1alpha1.ValueSource{Secret: "credentials", Key: "password"}},
			{Name: "COLOR", From: &v1alpha1.ValueSource{ConfigMap: "settings", Key: "color"}},
		}).
		AndHas(Probes, &v1alpha1.Probes{
			Readiness: &v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/", Port: 80}, Period: Lasting("1m")},
			Liveness: &v1alpha1.Probe{
				TCP:          &v1alpha1.TCPCheck{Port: 80},
				InitialDelay: Lasting("0s"), Timeout: Lasting("2s"), Failures: new(int32(5)),
			},
		}).
		AndHas(Resources, &v1alpha1.Resources{
			CPU:    &v1alpha1.Allowance{Request: Amount("0.5"), Limit: Amount("1")},
			Memory: &v1alpha1.Allowance{Request: Amount("64Mi"), Limit: Amount("128Mi")},
		})
}

// AComponent mints a stateless component named web that runs nginx, with
// no ports and its replicas left out, unless told otherwise.
var AComponent = mint.A(func(f *mint.Facts[v1alpha1.Component]) v1alpha1.Component {
	c := v1alpha1.Component{
		Name: f.Get(Name, "web"),
		Type: f.Get(Type, v1alpha1.ComponentTypeStateless),
		Properties: v1alpha1.Properties{
			Image:     f.Get(Image, "nginx:1.27"),
			Ports:     f.Get(Ports, nil),
			Env:       f.Get(Env, nil),
			Command:   f.Get(Command, nil),
			Args:      f.Get(Args, nil),
			Probes:    f.Get(Probes, nil),
			Resources: f.Get(Resources, nil),
			Volumes:   f.Mint(Volumes, mint.AListOf[v1alpha1.Volume]()),
		},
	}
	if f.Given(Replicas) {
		c.Properties.Replicas = new(f.Get(Replicas, 0))
	}
	return c
})
