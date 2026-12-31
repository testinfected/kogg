// Package component is the boundary between the controller and the types of
// components: what a type tells the controller, which reads and writes the
// cluster for it.
package component

import (
	"encoding/json"
	"fmt"
	"reflect"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/inspect"
)

// Type is a type of component: it renders the resources of its components,
// and names the related objects their status is judged from.
type Type interface {
	// Needs names the related objects the status of a component is judged
	// from: the controller reads those, and only those.
	Needs() []Need
	// Kinds returns an empty object of each kind the type may render,
	// whatever the component.
	Kinds() []client.Object
	// Render renders component c of the Application named application in
	// namespace.
	Render(application, namespace string, c v1alpha1.Component) Rendered
}

// Need is a kind of related object the status of a component is judged from,
// which its type doesn't render. The set is closed: the controller must be
// able to read each kind. Its value is the name a definition will give it.
type Need string

const (
	// ReplicaSets are the ReplicaSets of the component.
	ReplicaSets Need = "replicaSets"
	// Pods are the pods of the component.
	Pods Need = "pods"
)

// Rendered is a component as its type renders it.
type Rendered interface {
	// Resources returns the resources of the component, in the order they
	// are applied.
	Resources() []Resource
	// Report returns what the component tells about itself, from its
	// resources as applied and the related objects its type needs. It fails
	// when a resource can't be read as applied.
	Report(related Related) (Report, error)
}

// Report is what a component tells about itself once it is applied.
type Report struct {
	// Status is the status of the component, for people.
	Status v1alpha1.ComponentStatus
	// Rollout is how far the rollout of the component has gone.
	Rollout inspect.Rollout
}

// Related holds the related objects of a component, of the kinds its type
// needs.
type Related struct {
	ReplicaSets []apps.ReplicaSet
	Pods        []core.Pod
}

// Resource is a resource of a component: which one it is, and what Kogg
// applies. Only NewResource makes one, so that each can be given an owner.
type Resource struct {
	object        client.Object
	configuration runtime.ApplyConfiguration
	// own sets the owner on configuration, whose type only NewResource knows
	own func(owner *meta.OwnerReferenceApplyConfiguration)
}

// Ownable is a configuration of type C that can be given an owner, as the
// generated ones can.
type Ownable[C any] interface {
	runtime.ApplyConfiguration
	WithOwnerReferences(owners ...*meta.OwnerReferenceApplyConfiguration) C
}

// NewResource returns the resource that object names, for Kogg to apply
// configuration. The object is empty but for its name and its namespace.
func NewResource[C Ownable[C]](object client.Object, configuration C) Resource {
	return Resource{
		object:        object,
		configuration: configuration,
		own:           func(owner *meta.OwnerReferenceApplyConfiguration) { configuration.WithOwnerReferences(owner) },
	}
}

// OwnedBy makes owner an owner of the resource, once it is applied.
func (r Resource) OwnedBy(owner *meta.OwnerReferenceApplyConfiguration) {
	r.own(owner)
}

// Object returns an object of the kind of the resource, with its name and
// its namespace, to read it.
func (r Resource) Object() client.Object {
	return r.object
}

// Configuration returns what Kogg applies. Once it is, it holds the resource
// as the API server stored it.
func (r Resource) Configuration() runtime.ApplyConfiguration {
	return r.configuration
}

// ReadAs reads the resource as applied into object, a typed object of its
// kind: as the API server stored it, with its generation and its status. The
// cache may not have it yet.
func (r Resource) ReadAs(object client.Object) error {
	if err := convert(r.configuration, object); err != nil {
		return fmt.Errorf("failed to read %s as applied: %w", r, err)
	}
	return nil
}

// String names the resource by its kind and its name, such as
// Deployment "web". The kind is the Go type of its object, whose type meta is
// empty.
func (r Resource) String() string {
	return fmt.Sprintf("%s %q", reflect.TypeOf(r.object).Elem().Name(), r.object.GetName())
}

// convert reads configuration into object, through the JSON both stand for.
func convert(configuration runtime.ApplyConfiguration, object client.Object) error {
	data, err := json.Marshal(configuration)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, object)
}
