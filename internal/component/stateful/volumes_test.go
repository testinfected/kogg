package stateful_test

import (
	"testing"

	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/stateful"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestStatefulSetClaimsAVolumeOfItsSizeForEachReplica(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Volumes, AListOf(AVolume.ThatHas(VolumeName, "data").AndHas(Size, "64Mi"))))

	s := stateful.StatefulSet("shop", "demo", db)

	// The one template is named data, asks for 64Mi, and for the access mode ReadWriteOnce
	g.Expect(s.Spec.VolumeClaimTemplates).To(HaveExactElements(
		And(
			HaveField("Name", HaveValue(Equal("data"))),
			HaveField("Spec.AccessModes", HaveExactElements(core.ReadWriteOnce)),
			HaveField("Spec.Resources.Requests", HaveValue(
				HaveKeyWithValue(core.ResourceStorage, Amount("64Mi").Quantity))),
		)))
}

func TestStatefulSetClaimsEachVolumeInOrder(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Volumes, AListOf(
		AVolume.ThatHas(VolumeName, "logs"),
		AVolume.ThatHas(VolumeName, "data"),
	)))

	s := stateful.StatefulSet("shop", "demo", db)

	g.Expect(s.Spec.VolumeClaimTemplates).To(HaveExactElements(
		HaveField("Name", HaveValue(Equal("logs"))),
		HaveField("Name", HaveValue(Equal("data"))),
	))
}

func TestStatefulSetOfAComponentWithoutVolumesClaimsNone(t *testing.T) {
	g := NewWithT(t)

	s := stateful.StatefulSet("shop", "demo", Mint(AComponent))

	g.Expect(s.Spec.VolumeClaimTemplates).To(BeEmpty())
	g.Expect(s.Spec.Template.Spec.Containers).To(HaveExactElements(HaveField("VolumeMounts", BeEmpty())))
}

func TestContainerSeesEachVolumeAtItsPath(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Volumes, AListOf(
		AVolume.ThatHas(VolumeName, "data").AndHas(MountPath, "/var/lib/db"),
		AVolume.ThatHas(VolumeName, "logs").AndHas(MountPath, "/var/log/db"),
	)))

	s := stateful.StatefulSet("shop", "demo", db)

	g.Expect(s.Spec.Template.Spec.Containers).To(HaveExactElements(
		HaveField("VolumeMounts", HaveExactElements(
			And(HaveField("Name", HaveValue(Equal("data"))), HaveField("MountPath", HaveValue(Equal("/var/lib/db")))),
			And(HaveField("Name", HaveValue(Equal("logs"))), HaveField("MountPath", HaveValue(Equal("/var/log/db")))),
		)),
	))
}

func TestStatefulSetClaimsTheStorageClassOfItsVolume(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Volumes, AListOf(AVolume.ThatHas(StorageClass, "fast"))))

	s := stateful.StatefulSet("shop", "demo", db)

	// The one template names its storage class fast
	g.Expect(s.Spec.VolumeClaimTemplates).To(HaveExactElements(
		HaveField("Spec.StorageClassName", HaveValue(Equal("fast"))),
	))
}

func TestStatefulSetNamesNoStorageClassForAVolumeWithoutOne(t *testing.T) {
	g := NewWithT(t)
	db := Mint(AComponent.ThatHas(Volumes, AListOf(AVolume.ThatHas(StorageClass, ""))))

	s := stateful.StatefulSet("shop", "demo", db)

	// The one template names no storage class
	g.Expect(s.Spec.VolumeClaimTemplates).To(HaveExactElements(
		HaveField("Spec.StorageClassName", BeNil()),
	))
}
