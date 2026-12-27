package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

// What a test can say about a Deployment.
var (
	// wants is the number of replicas the Deployment asks for.
	wants = NewAttribute[*apps.Deployment, int32]()
	// available is the number of its replicas that are available.
	available = NewAttribute[*apps.Deployment, int32]()
	// namespace is the namespace of the Deployment.
	namespace = NewAttribute[*apps.Deployment, string]()
	// generation is the generation of the Deployment's spec.
	generation = NewAttribute[*apps.Deployment, int64]()
	// observedGeneration is the generation its controller last saw.
	observedGeneration = NewAttribute[*apps.Deployment, int64]()
	// oldPods is the number of pods left of an older template.
	oldPods = NewAttribute[*apps.Deployment, int32]()
)

// unseen is the state of a Deployment whose latest change its controller
// hasn't seen yet.
var unseen State[*apps.Deployment] = func(o Order[*apps.Deployment]) Order[*apps.Deployment] {
	return o.ThatHas(generation, 2).AndHas(observedGeneration, 1)
}

// aDeployment mints a Deployment that has rolled out: its controller saw
// its latest generation, and every replica it wants is updated and
// available, unless told otherwise.
var aDeployment = A(func(f *Facts[*apps.Deployment]) *apps.Deployment {
	want := f.Get(wants, 1)
	latest := f.Get(generation, 1)
	return &apps.Deployment{
		Namespace:  f.Get(namespace, "default"),
		Generation: latest,
		Spec:       apps.DeploymentSpec{Replicas: new(want)},
		Status: apps.DeploymentStatus{
			ObservedGeneration: f.Get(observedGeneration, latest),
			Replicas:           want + f.Get(oldPods, 0),
			UpdatedReplicas:    want,
			AvailableReplicas:  f.Get(available, want),
		},
	}
})

func TestStatusIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent.ThatHas(Name, "mailer")), Mint(aDeployment))

	g.Expect(status.Name).To(Equal("mailer"))
}

func TestComponentIsReadyWhenEveryReplicaIsUpdatedAndAvailable(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment))

	g.Expect(status.Ready).To(BeTrue())
}

func TestComponentIsNotReadyWhileSomeReplicasAreUnavailable(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.That(wants, 2).AndHas(available, 1)))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentNotReadySaysHowManyOfItsReplicasAreReady(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.That(wants, 2).AndHas(available, 1)))

	g.Expect(status.Message).To(Equal("1 of 2 replicas ready"))
}

func TestComponentReportsItsReplicasAsAvailableOverDesired(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.That(wants, 2).AndHas(available, 1)))

	g.Expect(status.Details).To(HaveKeyWithValue("replicas", "1/2"))
}

func TestExposedComponentReportsTheAddressOfItsService(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)), Mint(aDeployment.ThatHas(namespace, "demo")))

	g.Expect(status.Details).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestComponentWithoutPortsReportsNoAddress(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment))

	g.Expect(status.Details).NotTo(HaveKey("address"))
}

func TestComponentReadyHasNoMessage(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment))

	g.Expect(status.Message).To(BeEmpty())
}

func TestComponentIsNotReadyBeforeTheDeploymentControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)
	status := stateless.Status(Mint(AComponent), Mint(aDeployment.ThatIs(unseen)))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentIsNotReadyWhilePodsOfAnOlderTemplateRemain(t *testing.T) {
	g := NewWithT(t)
	status := stateless.Status(Mint(AComponent), Mint(aDeployment.That(wants, 2).AndHas(oldPods, 1)))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentNotReadyDoesNotCountPodsOfAnOlderTemplateAsReady(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.ThatHas(oldPods, 1)))

	g.Expect(status.Message).To(Equal("0 of 1 replicas ready"))
}

func TestComponentDoesNotReportPodsOfAnOlderTemplateAsReadyReplicas(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.ThatHas(oldPods, 1)))

	g.Expect(status.Details).To(HaveKeyWithValue("replicas", "0/1"))
}

func TestComponentScaledToZeroIsReadyOnceItsPodsAreGone(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(Mint(AComponent), Mint(aDeployment.That(wants, 0)))

	g.Expect(status.Ready).To(BeTrue())
}
