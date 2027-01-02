package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Application describes an application as components that run on
// Kubernetes. Kogg creates the resources of each component.
//
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=kogg
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="size(self.metadata.name) <= 63",message="the name of an Application must be at most 63 characters, as it becomes a label value"
type Application struct {
	meta.TypeMeta   `json:",inline"`
	meta.ObjectMeta `json:"metadata,omitempty"`

	// Spec describes the application.
	Spec ApplicationSpec `json:"spec"`

	// Status reports whether the application and its components are ready.
	// Only Kogg writes it.
	Status ApplicationStatus `json:"status,omitempty"`
}

// ApplicationStatus reports whether an application and its components are
// ready.
type ApplicationStatus struct {
	// ObservedGeneration is the generation of the Application this status
	// describes.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions are the standard conditions of the Application. Ready is
	// true when every component is ready.
	//
	// +listType=map
	// +listMapKey=type
	Conditions []meta.Condition `json:"conditions,omitempty"`

	// Components report whether each component is ready, in the order of
	// the spec.
	//
	// +listType=map
	// +listMapKey=name
	Components []ComponentStatus `json:"components,omitempty"`
}

// ComponentStatus reports whether a component is ready.
type ComponentStatus struct {
	// Name is the name of the component.
	Name string `json:"name"`

	// Ready is true when the workload of the component runs what was last
	// applied: every desired replica is updated and available.
	Ready bool `json:"ready"`

	// Message says why the component isn't ready, for people to read.
	//
	// +optional
	Message string `json:"message,omitempty"`

	// Observations are short facts about what runs, by name, for people to
	// read, such as the replicas of its workload or the address of its
	// Service, chosen by its component type. Tools must not rely on them:
	// they read the conditions and ready instead.
	//
	// +optional
	Observations map[string]string `json:"observations,omitempty"`
}

// ApplicationList is a list of Applications.
//
// +kubebuilder:object:root=true
type ApplicationList struct {
	meta.TypeMeta `json:",inline"`
	meta.ListMeta `json:"metadata,omitempty"`

	Items []Application `json:"items"`
}

// ApplicationSpec describes an application.
type ApplicationSpec struct {
	// Components are the parts of the application that run on the cluster,
	// each with a name of its own.
	//
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	Components []Component `json:"components"`
}

// Component is one part of an Application that runs on the cluster. It names
// a component type and gives the values of its parameters.
type Component struct {
	// Name names the component, and the resources created for it: a DNS
	// label of lowercase letters, digits and dashes, starting with a letter.
	//
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`

	// Type is the component type the component is an instance of.
	Type ComponentType `json:"type"`

	// Properties are the values the component gives to the parameters of its
	// type.
	Properties Properties `json:"properties"`
}

// ComponentType names a component type.
//
// +kubebuilder:validation:Enum=stateless;stateful
type ComponentType string

// The component types built into Kogg.
const (
	// ComponentTypeStateless is the built-in component type for a
	// long-running container whose replicas are interchangeable.
	ComponentTypeStateless ComponentType = "stateless"
	// ComponentTypeStateful is the built-in component type for a
	// long-running container whose replicas each keep a name.
	ComponentTypeStateful ComponentType = "stateful"
)

// Properties are the properties of a component, shared by the built-in types.
type Properties struct {
	// Image is the container image to run.
	//
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// Replicas is the number of pods to run, 1 unless given.
	//
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`

	// Ports are the ports the container listens on. A component with ports
	// is reachable inside the cluster by its name, through a Service named
	// after it. When there are several, each needs a name.
	//
	// +optional
	// +listType=map
	// +listMapKey=port
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:XValidation:rule="self.size() <= 1 || self.all(p, has(p.name))",message="ports must all be named when there are several"
	Ports []Port `json:"ports,omitempty"`

	// Env are the environment variables of the container.
	//
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=256
	Env []EnvVar `json:"env,omitempty"`

	// Command is the program the container runs, with its first arguments,
	// the entrypoint of the image unless given.
	//
	// +optional
	Command []string `json:"command,omitempty"`

	// Args are the arguments of the command. Unless given, they are those of
	// the image, or none when the component gives its own command.
	//
	// +optional
	Args []string `json:"args,omitempty"`

	// Probes are how Kubernetes checks the health of the component.
	//
	// +optional
	Probes *Probes `json:"probes,omitempty"`

	// Resources are the CPU and the memory of the container.
	//
	// +optional
	Resources *Resources `json:"resources,omitempty"`

	// Volumes are the storage of a stateful component. Each replica has its
	// own for each volume, which outlives the component and its Application:
	// Kogg never deletes it.
	//
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=16
	Volumes []Volume `json:"volumes,omitempty"`
}

// Volume is storage that each replica of a component has for itself.
type Volume struct {
	// Name is the name of the volume, unique in its component.
	Name string `json:"name"`

	// Path is where the container sees the volume, such as
	// /var/lib/postgresql.
	Path string `json:"path"`

	// Size is how much the volume of each replica holds, such as 10Gi.
	Size Quantity `json:"size"`

	// StorageClass is the kind of storage of the volume, one of the storage
	// classes of the cluster, its default one unless given.
	//
	// +optional
	StorageClass string `json:"storageClass,omitempty"`
}

// Resources are the CPU and the memory of a container.
type Resources struct {
	// CPU is the CPU of the container, in cores, such as 500m for half a
	// core.
	//
	// +optional
	CPU *Allowance `json:"cpu,omitempty"`

	// Memory is the memory of the container, in bytes, such as 128Mi.
	//
	// +optional
	Memory *Allowance `json:"memory,omitempty"`
}

// Allowance is how much of a resource a container needs, and may use at
// most.
//
// +kubebuilder:validation:XValidation:rule="!(has(self.request) && has(self.limit) && quantity(string(self.limit)).isLessThan(quantity(string(self.request))))",message="the request must not be above the limit"
type Allowance struct {
	// Request is how much the container needs: Kubernetes runs it only where
	// that much is free.
	//
	// +optional
	Request *Quantity `json:"request,omitempty"`

	// Limit is how much the container may use at most.
	//
	// +optional
	Limit *Quantity `json:"limit,omitempty"`
}

// Quantity is an amount of a resource, in the notation of Kubernetes, such
// as 500m or 128Mi.
//
// +kubebuilder:validation:Type=""
// +kubebuilder:validation:XIntOrString
// +kubebuilder:validation:MaxLength=32
// +kubebuilder:validation:Pattern=`^(\+|-)?(([0-9]+(\.[0-9]*)?)|(\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\+|-)?(([0-9]+(\.[0-9]*)?)|(\.[0-9]+))))?$`
// +kubebuilder:validation:XValidation:rule="!quantity(string(self)).isLessThan(quantity('0'))",message="a quantity must not be negative"
type Quantity struct {
	resource.Quantity `json:"-"`
}

// Port is a port a container listens on, exposed by the Service of its
// component on the same number, over TCP.
type Port struct {
	// Port is the number of the port, on the container and on the Service.
	//
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port"`

	// Name names the port, unnamed unless given: an IANA service name of
	// lowercase letters, digits and dashes, as Kubernetes requires.
	//
	// +optional
	// +kubebuilder:validation:MaxLength=15
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name,omitempty"`
}

// EnvVar is an environment variable of a container.
//
// +kubebuilder:validation:XValidation:rule="has(self.value) != has(self.from)",message="a variable takes either a value or from"
type EnvVar struct {
	// Name is the name of the variable.
	//
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Value is the value of the variable, which may be empty.
	//
	// +optional
	Value *string `json:"value,omitempty"`

	// From is where the variable takes its value from, instead of Value.
	//
	// +optional
	From *ValueSource `json:"from,omitempty"`
}

// ValueSource is a key that holds a value, in the namespace of the
// Application. Kubernetes gives the value to the container: Kogg never reads
// it.
//
// +kubebuilder:validation:XValidation:rule="has(self.secret) != has(self.configMap)",message="from takes either a secret or a configMap"
type ValueSource struct {
	// Secret is the name of the Secret that holds the key.
	//
	// +optional
	// +kubebuilder:validation:MinLength=1
	Secret string `json:"secret,omitempty"`

	// ConfigMap is the name of the ConfigMap that holds the key.
	//
	// +optional
	// +kubebuilder:validation:MinLength=1
	ConfigMap string `json:"configMap,omitempty"`

	// Key is the key that holds the value.
	//
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[-._a-zA-Z0-9]+$`
	Key string `json:"key"`
}

// Probes are how Kubernetes checks the health of a component.
type Probes struct {
	// Readiness tells that the component can answer requests: it receives
	// none while this probe fails.
	//
	// +optional
	Readiness *Probe `json:"readiness,omitempty"`

	// Liveness tells that the component still works: its container is
	// restarted when this probe fails.
	//
	// +optional
	Liveness *Probe `json:"liveness,omitempty"`
}

// Probe is a check that Kubernetes makes again and again on a container.
//
// +kubebuilder:validation:XValidation:rule="[has(self.http), has(self.tcp), has(self.command)].exists_one(given, given)",message="a probe makes exactly one check: http, tcp or command"
type Probe struct {
	// HTTP succeeds when a request gets a successful answer.
	//
	// +optional
	HTTP *HTTPCheck `json:"http,omitempty"`
	// TCP succeeds when a connection opens.
	//
	// +optional
	TCP *TCPCheck `json:"tcp,omitempty"`

	// Command succeeds when this command, run in the container, does.
	//
	// +kubebuilder:validation:MinItems=1
	// +optional
	Command []string `json:"command,omitempty"`

	// InitialDelay is the time between the start of the container and the
	// first check. Kubernetes doesn't wait when not given.
	//
	// +optional
	InitialDelay *Duration `json:"initialDelay,omitempty"`

	// Period is the time between two checks. Kubernetes checks every 10
	// seconds when not given.
	//
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1s')",message="a period is in whole seconds, at least 1s"
	// +optional
	Period *Duration `json:"period,omitempty"`

	// Timeout is how long a check may take before it fails. Kubernetes gives
	// it 1 second when not given.
	//
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1s')",message="a timeout is in whole seconds, at least 1s"
	// +optional
	Timeout *Duration `json:"timeout,omitempty"`

	// Failures is how many checks in a row must fail for the probe to fail.
	// Kubernetes takes 3 when not given.
	//
	// +kubebuilder:validation:Minimum=1
	// +optional
	Failures *int32 `json:"failures,omitempty"`
}

// Duration is a length of time, such as 30s or 5m.
//
// +kubebuilder:validation:Type=string
// +kubebuilder:validation:XValidation:rule="duration(self).getMilliseconds() % 1000 == 0",message="a duration is in whole seconds"
// +kubebuilder:validation:XValidation:rule="duration(self) <= duration('24h')",message="a duration is at most 24h"
type Duration struct {
	meta.Duration `json:"-"`
}

// HTTPCheck is a request to a container.
type HTTPCheck struct {
	// Path is the path to request.
	//
	// +kubebuilder:validation:Pattern=`^/`
	Path string `json:"path"`

	// Port is the port to send the request to.
	//
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port"`
}

// TCPCheck is a connection to a container.
type TCPCheck struct {
	// Port is the port to connect to.
	//
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port"`
}
