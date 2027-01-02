package apitest

import (
	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a volume.
var (
	// VolumeName is the name of the volume.
	VolumeName = mint.NewAttribute[v1alpha1.Volume, string]()
	// MountPath is where the container sees the volume.
	MountPath = mint.NewAttribute[v1alpha1.Volume, string]()
	// Size is the size of the volume, written as in an Application: 64Mi.
	Size = mint.NewAttribute[v1alpha1.Volume, string]()
	// StorageClass is the storage class of the volume.
	StorageClass = mint.NewAttribute[v1alpha1.Volume, string]()
)

// AVolume mints a volume of 64Mi named data, at /data, of the default
// storage class, unless told otherwise.
var AVolume = mint.A(func(f *mint.Facts[v1alpha1.Volume]) v1alpha1.Volume {
	return v1alpha1.Volume{
		Name:         f.Get(VolumeName, "data"),
		Path:         f.Get(MountPath, "/data"),
		Size:         *Amount(f.Get(Size, "64Mi")),
		StorageClass: f.Get(StorageClass, ""),
	}
})
