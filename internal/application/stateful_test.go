package application_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	. "github.com/testinfected/kogg/internal/mint"
)

// db orders a stateful component named db.
var db = AComponent.ThatHas(Name, "db").AndHas(Type, "stateful")

func TestStatusFollowsTheStatefulSetWithoutTheApplicationBeingApplied(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, db)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)
	settle(t, app)

	rollOutStatefulSet(t, client.ObjectKey{Namespace: ns, Name: "db"})

	eventuallyReady(t, app, meta.ConditionTrue)
	g.Expect(app.Status.Components).To(HaveExactElements(HaveField("Ready", BeTrue())))
}

// rollOutStatefulSet writes the status the StatefulSet controller would once
// every replica of the StatefulSet runs its latest template and is ready:
// envtest has no StatefulSet controller.
func rollOutStatefulSet(t *testing.T, key client.ObjectKey) {
	t.Helper()
	var statefulSet apps.StatefulSet
	eventuallyGet(t, key, &statefulSet)
	replicas := *statefulSet.Spec.Replicas
	statefulSet.Status = apps.StatefulSetStatus{
		ObservedGeneration: statefulSet.Generation,
		Replicas:           replicas,
		UpdatedReplicas:    replicas,
		ReadyReplicas:      replicas,
	}
	NewWithT(t).Expect(k8s.Status().Update(t.Context(), &statefulSet)).To(Succeed())
}

func TestStatefulSetCreatedBySomeoneElseIsLeftUnchanged(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignStatefulSet(ns, "db", "postgres:16")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())
	app := shop(ns, db)

	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyStalled(t, app, `StatefulSet "db" exists and the Application doesn't control it`)

	var statefulSet apps.StatefulSet
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(foreign), &statefulSet)).To(Succeed())
	g.Expect(statefulSet.Spec.Template.Spec.Containers).To(HaveExactElements(HaveField("Image", "postgres:16")))
	g.Expect(statefulSet.OwnerReferences).To(BeEmpty())
}

// foreignStatefulSet returns a StatefulSet that no Application controls. It
// has Kogg's own labels and the name of its Service, so that only the
// ownership check protects it: neither its selector nor the name of its
// Service can change, so others would already make the apply fail.
func foreignStatefulSet(ns, name, image string) *apps.StatefulSet {
	labels := map[string]string{v1alpha1.ApplicationLabel: "shop", v1alpha1.ComponentLabel: name}
	return &apps.StatefulSet{
		Name: name, Namespace: ns,
		Spec: apps.StatefulSetSpec{
			ServiceName: name,
			Selector:    &meta.LabelSelector{MatchLabels: labels},
			Template: core.PodTemplateSpec{
				Labels: labels,
				Spec:   core.PodSpec{Containers: []core.Container{{Name: name, Image: image}}},
			},
		},
	}
}

func TestStatefulSetOfTheLastStatefulComponentIsRemovedWithIt(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web := AComponent
	app := shop(ns, web, db)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyOnly(t, ns, &apps.StatefulSetList{}, "db")

	change(t, app, web)

	eventuallyOnly(t, ns, &apps.StatefulSetList{})
}

func TestUnchangedStatefulComponentIsLeftAsItIs(t *testing.T) {
	expectStatefulLeftAsItIs(t, db.ThatIs(FullySet))
}

func TestVolumeWhoseSizeKubernetesWritesAnotherWayIsLeftAsItIs(t *testing.T) {
	expectStatefulLeftAsItIs(t, db.ThatHas(Volumes, AListOf(AVolume.ThatHas(Size, "1024Mi"))))
}

// expectStatefulLeftAsItIs checks that Kogg writes nothing to the Service
// and the StatefulSet of a component named db when it reconciles its
// Application again, here because a component was added.
func expectStatefulLeftAsItIs(t *testing.T, db Order[v1alpha1.Component]) {
	t.Helper()
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, db)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	key := client.ObjectKey{Namespace: ns, Name: "db"}
	var service core.Service
	var statefulSet apps.StatefulSet
	eventuallyGet(t, key, &service)
	eventuallyGet(t, key, &statefulSet)

	change(t, app, db, AComponent.ThatHas(Name, "mailer"))
	eventuallyOnly(t, ns, &apps.DeploymentList{}, "mailer")
	eventuallyReady(t, app, meta.ConditionFalse)

	// A refused change writes nothing either, and the component says so
	g.Expect(app.Status.Components).To(ContainElement(And(
		HaveField("Name", "db"),
		HaveField("Message", "0 of 1 replicas ready"),
	)))
	expectUnwritten(t, &service)
	expectUnwritten(t, &statefulSet)
}

// expectUnwritten checks that nothing wrote to resource since it was read,
// and reads it again.
func expectUnwritten(t *testing.T, resource client.Object) {
	t.Helper()
	g := NewWithT(t)
	unchanged := resource.GetResourceVersion()
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(resource), resource)).To(Succeed())
	g.Expect(resource.GetResourceVersion()).To(Equal(unchanged), "resource version of the %T: nothing wrote to it", resource)
}
