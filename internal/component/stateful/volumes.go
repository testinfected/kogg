package stateful

import (
	kube "k8s.io/api/core/v1" //nolint:importas // the apply configurations of core are core here
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// claimTemplates renders the claim template of each of volumes, in their
// order.
func claimTemplates(volumes []v1alpha1.Volume) []*core.PersistentVolumeClaimApplyConfiguration {
	templates := make([]*core.PersistentVolumeClaimApplyConfiguration, 0, len(volumes))
	for _, volume := range volumes {
		templates = append(templates, claimTemplate(volume))
	}
	return templates
}

// mounts renders where the container sees each of volumes, in their order.
// Kubernetes gives each pod the volumes of that name, from its own claims.
func mounts(volumes []v1alpha1.Volume) []*core.VolumeMountApplyConfiguration {
	mounts := make([]*core.VolumeMountApplyConfiguration, 0, len(volumes))
	for _, volume := range volumes {
		mounts = append(mounts, core.VolumeMount().WithName(volume.Name).WithMountPath(volume.Path))
	}
	return mounts
}

// claimTemplate renders the template of the claims on volume, from which
// Kubernetes makes the claim of each replica. It is named after the volume,
// and asks for its size, for one node at a time. Without a storage class, it
// names none, and Kubernetes gives the claims the default one of the cluster.
func claimTemplate(v v1alpha1.Volume) *core.PersistentVolumeClaimApplyConfiguration {
	claim := &core.PersistentVolumeClaimApplyConfiguration{}
	spec := core.PersistentVolumeClaimSpec().
		WithAccessModes(kube.ReadWriteOnce).
		WithResources(core.VolumeResourceRequirements().
			WithRequests(kube.ResourceList{kube.ResourceStorage: v.Size.Quantity}))
	if v.StorageClass != "" {
		spec.WithStorageClassName(v.StorageClass)
	}

	return claim.WithName(v.Name).WithSpec(spec)
}
