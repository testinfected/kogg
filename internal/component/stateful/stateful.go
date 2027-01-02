// Package stateful renders the resources of a component of the built-in
// stateful type: a long-running container whose replicas each keep a name.
package stateful

import (
	apps "k8s.io/client-go/applyconfigurations/apps/v1"
	core "k8s.io/client-go/applyconfigurations/core/v1"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/container"
	"github.com/testinfected/kogg/internal/component/service"
)

// StatefulSet renders the StatefulSet of component c of the Application named
// application in namespace, as the apply configuration of the fields Kogg
// manages. Its pods get their names under the Service of the component. They
// start one after the other, each once the one before is ready, and are
// replaced the other way round. Both are the defaults of Kubernetes, written
// so that Kogg keeps them.
//
//nolint:revive // named after the kind it renders, as Service is
func StatefulSet(application, namespace string, c v1alpha1.Component) *apps.StatefulSetApplyConfiguration {
	labels := component.Labels(application, c.Name)
	spec := apps.StatefulSetSpec().
		WithServiceName(c.Name).
		WithPodManagementPolicy("OrderedReady").
		WithUpdateStrategy(apps.StatefulSetUpdateStrategy().WithType("RollingUpdate")).
		WithSelector(meta.LabelSelector().WithMatchLabels(component.Selector(application, c.Name))).
		WithTemplate(core.PodTemplateSpec().
			WithLabels(labels).
			WithSpec(core.PodSpec().
				WithContainers(container.Of(c).WithVolumeMounts(mounts(c.Properties.Volumes)...)))).
		WithVolumeClaimTemplates(claimTemplates(c.Properties.Volumes)...)
	if c.Properties.Replicas != nil {
		spec.WithReplicas(*c.Properties.Replicas)
	}
	return apps.StatefulSet(c.Name, namespace).
		WithLabels(labels).
		WithSpec(spec)
}

// Service renders the Service of component c of the Application named
// application in namespace. It has no address of its own: the name of the
// component resolves to its replicas, and each replica has a name under it.
func Service(application, namespace string, c v1alpha1.Component) *core.ServiceApplyConfiguration {
	return core.Service(c.Name, namespace).
		WithLabels(component.Labels(application, c.Name)).
		WithSpec(core.ServiceSpec().
			WithType("ClusterIP").
			WithClusterIP("None").
			WithSelector(component.Selector(application, c.Name)).
			WithPorts(service.Ports(c.Properties.Ports)...))
}
