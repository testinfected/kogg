package application_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	admission "k8s.io/api/admissionregistration/v1"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	events "k8s.io/api/events/v1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/rest"
	record "k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/application"
	. "github.com/testinfected/kogg/internal/mint"
	"github.com/testinfected/kogg/internal/scheme"
	"github.com/testinfected/kogg/internal/testenv"
)

var (
	// cfg reaches the envtest API server, on which the controller runs.
	cfg *rest.Config
	// k8s is a client of the envtest API server.
	k8s client.Client
)

func TestMain(m *testing.M) {
	os.Exit(runWithEnvtest(m))
}

// runWithEnvtest runs the tests against an envtest API server, with the
// controller running on it.
func runWithEnvtest(m *testing.M) int {
	var stop func()
	var err error
	cfg, stop, err = testenv.Start()
	if err != nil {
		return fail(err)
	}
	defer stop()

	scheme, err := scheme.New()
	if err != nil {
		return fail(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := startManager(ctx, cfg, scheme); err != nil {
		return fail(err)
	}
	if k8s, err = client.New(cfg, client.Options{Scheme: scheme}); err != nil {
		return fail(err)
	}
	return m.Run()
}

// unwatched is the name of the Applications the running controller doesn't
// see, for a test to reconcile them itself, exactly when it means to.
const unwatched = "unwatched"

// startManager runs a manager with the Application controller until ctx is
// done. It sees every Application but those named unwatched.
func startManager(ctx context.Context, cfg *rest.Config, scheme *runtime.Scheme) error {
	watched := application.CacheOptions()
	watched.ByObject[&v1alpha1.Application{}] = cache.ByObject{
		Field: fields.OneTermNotEqualSelector("metadata.name", unwatched),
	}
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:  scheme,
		Cache:   watched,
		Metrics: metricsserver.Options{BindAddress: "0"},
	})
	if err != nil {
		return fmt.Errorf("failed to create the manager: %w", err)
	}
	if err := application.NewReconciler(mgr).SetupWithManager(mgr); err != nil {
		return fmt.Errorf("failed to set up the Application controller: %w", err)
	}
	go func() {
		if err := mgr.Start(ctx); err != nil {
			panic(err)
		}
	}()
	return nil
}

// fail reports why the tests can't run, and returns their exit code.
func fail(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 1
}

// newNamespace creates a namespace of its own for a test.
func newNamespace(t *testing.T) string {
	t.Helper()
	ns := &core.Namespace{GenerateName: "test-"}
	NewWithT(t).Expect(k8s.Create(t.Context(), ns)).To(Succeed())
	return ns.Name
}

// shop returns an Application named shop with the components, in
// namespace ns.
func shop(ns string, components ...Order[v1alpha1.Component]) *v1alpha1.Application {
	return Mint(AnApplication.ThatHas(Namespace, ns).AndHas(Components, AListOf(components...)))
}

// blog returns an Application named blog in namespace ns, whose component
// has the name of the component of shop, web, and runs ghost.
func blog(ns string) *v1alpha1.Application {
	return Mint(AnApplication.ThatHas(AppName, "blog").AndHas(Namespace, ns).
		AndHas(Components, AListOf(AComponent.ThatHas(Image, "ghost:5"))))
}

// eventuallyGet waits until the object of key exists, and reads it into obj.
func eventuallyGet(t *testing.T, key client.ObjectKey, obj client.Object) {
	t.Helper()
	NewWithT(t).Eventually(func() error { return k8s.Get(t.Context(), key, obj) }).
		WithTimeout(10 * time.Second).Should(Succeed())
}

func TestComponentBecomesADeploymentOwnedByTheApplication(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent.ThatHas(Replicas, 2))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)

	g.Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
	g.Expect(deployment.Spec.Template.Spec.Containers).To(HaveExactElements(
		HaveField("Image", "nginx:1.27"),
	))
	g.Expect(deployment.OwnerReferences).To(HaveExactElements(And(
		HaveField("Kind", "Application"),
		HaveField("Name", "shop"),
		HaveField("UID", app.UID),
		HaveField("Controller", HaveValue(BeTrue())),
	)))
	g.Expect(deployment.ManagedFields).To(ContainElement(And(
		HaveField("Manager", "kogg"),
		HaveField("Operation", meta.ManagedFieldsOperationApply),
	)))
}

func TestEachComponentBecomesItsOwnDeployment(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent, AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4"))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	g.Eventually(func(g Gomega) {
		var list apps.DeploymentList
		g.Expect(k8s.List(t.Context(), &list, client.InNamespace(ns))).To(Succeed())
		g.Expect(list.Items).To(ConsistOf(
			And(HaveField("Name", "web"), HaveField("Spec.Template.Spec.Containers", HaveExactElements(HaveField("Image", "nginx:1.27")))),
			And(HaveField("Name", "mailer"), HaveField("Spec.Template.Spec.Containers", HaveExactElements(HaveField("Image", "registry.example.com/mailer:1.4")))),
		))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestReplicasDefaultToOne(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	g.Expect(app.Spec.Components[0].Properties.Replicas).To(HaveValue(BeEquivalentTo(1)))
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)
	g.Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(1)))
}

func TestDeploymentChangedByHandIsReconciled(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), shop(ns, AComponent))).To(Succeed())
	key := client.ObjectKey{Namespace: ns, Name: "web"}
	var deployment apps.Deployment
	eventuallyGet(t, key, &deployment)

	deployment.Spec.Template.Spec.Containers[0].Image = "nginx:1.26"
	g.Expect(k8s.Update(t.Context(), &deployment)).To(Succeed())

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), key, &deployment)).To(Succeed())
		g.Expect(deployment.Spec.Template.Spec.Containers[0].Image).To(Equal("nginx:1.27"))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestComponentWithPortsGetsAServiceOwnedByTheApplication(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 80}}))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	var service core.Service
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &service)

	g.Expect(service.Spec.Ports).To(HaveExactElements(And(
		HaveField("Port", BeEquivalentTo(80)),
		HaveField("TargetPort.IntVal", BeEquivalentTo(80)),
	)))
	g.Expect(service.OwnerReferences).To(HaveExactElements(And(
		HaveField("Kind", "Application"),
		HaveField("UID", app.UID),
		HaveField("Controller", HaveValue(BeTrue())),
	)))
}

func TestComponentWithoutPortsGetsNoService(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), shop(ns, AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4")))).To(Succeed())

	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "mailer"}, &deployment)

	var services core.ServiceList
	g.Expect(k8s.List(t.Context(), &services, client.InNamespace(ns))).To(Succeed())
	g.Expect(services.Items).To(BeEmpty())
}

// eventuallyConflict waits until the Application named name records that it
// left a resource of kind alone, as it doesn't control it.
func eventuallyConflict(t *testing.T, ns, name, kind string) {
	t.Helper()
	NewWithT(t).Eventually(func(g Gomega) {
		var list events.EventList
		g.Expect(k8s.List(t.Context(), &list, client.InNamespace(ns))).To(Succeed())
		g.Expect(list.Items).To(ContainElement(And(
			HaveField("Regarding.Kind", "Application"),
			HaveField("Regarding.Name", name),
			HaveField("Type", core.EventTypeWarning),
			HaveField("Reason", v1alpha1.ResourceConflictReason),
			HaveField("Related.Kind", kind),
		)))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

// foreignDeployment returns a Deployment that no Application controls. It
// has Kogg's own labels, so that only the ownership check protects it: a
// different selector would already make the apply fail, as a Deployment's
// selector can't change.
func foreignDeployment(ns, name, image string) *apps.Deployment {
	labels := map[string]string{"kogg.io/application": "shop", "kogg.io/component": name}
	return &apps.Deployment{
		Name: name, Namespace: ns,
		Spec: apps.DeploymentSpec{
			Selector: &meta.LabelSelector{MatchLabels: labels},
			Template: core.PodTemplateSpec{
				Labels: labels,
				Spec:   core.PodSpec{Containers: []core.Container{{Name: name, Image: image}}},
			},
		},
	}
}

func TestDeploymentCreatedBySomeoneElseIsLeftUnchanged(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignDeployment(ns, "web", "nginx:1.26")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())

	g.Expect(k8s.Create(t.Context(), shop(ns, AComponent))).To(Succeed())
	eventuallyConflict(t, ns, "shop", "Deployment")

	var deployment apps.Deployment
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(foreign), &deployment)).To(Succeed())
	g.Expect(deployment.Spec.Template.Spec.Containers).To(HaveExactElements(HaveField("Image", "nginx:1.26")))
	g.Expect(deployment.OwnerReferences).To(BeEmpty())
}

// foreignService returns a Service that no Application controls.
func foreignService(ns, name string) *core.Service {
	return &core.Service{
		Name: name, Namespace: ns,
		Spec: core.ServiceSpec{
			Selector: map[string]string{"app": name},
			Ports:    []core.ServicePort{{Port: 8080}},
		},
	}
}

func TestServiceCreatedBySomeoneElseIsLeftUnchanged(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignService(ns, "web")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())

	g.Expect(k8s.Create(t.Context(), shop(ns, AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 80}})))).To(Succeed())
	eventuallyConflict(t, ns, "shop", "Service")

	var service core.Service
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(foreign), &service)).To(Succeed())
	g.Expect(service.Spec.Selector).To(Equal(map[string]string{"app": "web"}))
	g.Expect(service.Spec.Ports).To(HaveExactElements(HaveField("Port", BeEquivalentTo(8080))))
	g.Expect(service.OwnerReferences).To(BeEmpty())
}

func TestResourceOfAnotherApplicationIsLeftUnchanged(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), shop(ns, AComponent))).To(Succeed())
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)
	blog := blog(ns)

	g.Expect(k8s.Create(t.Context(), blog)).To(Succeed())
	eventuallyConflict(t, ns, "blog", "Deployment")

	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(&deployment), &deployment)).To(Succeed())
	g.Expect(deployment.Spec.Template.Spec.Containers).To(HaveExactElements(HaveField("Image", "nginx:1.27")))
	g.Expect(deployment.OwnerReferences).To(HaveExactElements(HaveField("Name", "shop")))
}

func TestStatusDescribesTheLatestGenerationOfTheApplication(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(app.Status.ObservedGeneration).To(Equal(app.Generation))
		g.Expect(app.Status.Components).To(HaveExactElements(HaveField("Name", "web")))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestStatusFollowsTheDeploymentWithoutTheApplicationBeingApplied(t *testing.T) {
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	NewWithT(t).Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)

	rollOut(t, client.ObjectKey{Namespace: ns, Name: "web"})

	eventuallyReady(t, app, meta.ConditionTrue)
	NewWithT(t).Expect(app.Status.Components).To(HaveExactElements(HaveField("Ready", BeTrue())))
}

func TestStatusSaysWhyThePodsDontRunWithoutTheApplicationBeingApplied(t *testing.T) {
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	NewWithT(t).Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)
	changed(t, app, "1")
	settle(t, app)

	run(t, ns, "web", Mint(APod.ThatHas(TemplateHash, "1").AndHas(Containers, AListOf(
		AContainer.ThatHas(ContainerImage, "registry.invalid/web:0.0.0").AndHas(WaitingReason, "ErrImagePull")))))

	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(app.Status.Components).To(HaveExactElements(
			HaveField("Message", `0 of 1 replicas ready: image "registry.invalid/web:0.0.0" can't be pulled`)))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestContainerThatEndsAgainWritesNoStatus(t *testing.T) {
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	NewWithT(t).Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)
	changed(t, app, "1")
	settle(t, app)
	run(t, ns, "web", Mint(APod.ThatHas(TemplateHash, "1").AndHas(Containers, AListOf(
		AContainer.ThatHas(EndReason, "Error").AndHas(ExitCode, 3).AndHas(Restarts, 1)))))
	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(app.Status.Components).To(HaveExactElements(
			HaveField("Message", "0 of 1 replicas ready: the container exits with code 3, and is restarted")))
	}).WithTimeout(10 * time.Second).Should(Succeed())
	settle(t, app)

	restart(t, client.ObjectKey{Namespace: ns, Name: "web-1"})

	settle(t, app)
}

// restart counts one more restart of each container of the pod of key, as
// the kubelet would once a container ended again, which reconciles its
// Application.
func restart(t *testing.T, key client.ObjectKey) {
	t.Helper()
	g := NewWithT(t)
	var pod core.Pod
	g.Expect(k8s.Get(t.Context(), key, &pod)).To(Succeed())
	for i := range pod.Status.ContainerStatuses {
		pod.Status.ContainerStatuses[i].RestartCount++
	}
	g.Expect(k8s.Status().Update(t.Context(), &pod)).To(Succeed())
}

func TestPodOfAnOlderChangeWritesNoStatus(t *testing.T) {
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	NewWithT(t).Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)
	changed(t, app, "old", "new")
	settle(t, app)

	run(t, ns, "web", Mint(APod.ThatHas(TemplateHash, "old").AndHas(Containers, AListOf(
		AContainer.ThatHas(EndReason, "Error").AndHas(ExitCode, 3)))))

	settle(t, app)
}

// changed writes what the Deployment controller would once the Deployment
// web of app went through one change for each hash, the latest last, which
// envtest doesn't do: a ReplicaSet of each change, at revisions 1, 2 and on,
// and the Deployment at the latest revision, with one replica of each
// change. It waits until the status of app says so: the rollout is done
// after a single change, and has every replica updated after more.
func changed(t *testing.T, app *v1alpha1.Application, hashes ...string) {
	t.Helper()
	g := NewWithT(t)
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: app.Namespace, Name: "web"}, &deployment)
	for i, hash := range hashes {
		g.Expect(k8s.Create(t.Context(), replicaSetOf(&deployment, hash, strconv.Itoa(i+1)))).To(Succeed())
	}

	revised := deployment.DeepCopy()
	revised.Annotations = map[string]string{revisionAnnotation: strconv.Itoa(len(hashes))}
	g.Expect(k8s.Patch(t.Context(), revised, client.MergeFrom(&deployment))).To(Succeed())
	revised.Status = apps.DeploymentStatus{
		ObservedGeneration: revised.Generation,
		Replicas:           int32(len(hashes)),
		UpdatedReplicas:    1,
	}
	g.Expect(k8s.Status().Update(t.Context(), revised)).To(Succeed())

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(Or(
			BeNil(), HaveValue(HaveField("Message", ContainSubstring("1 of 1 replicas updated")))),
			"Reconciling condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

// revisionAnnotation is where the Deployment controller writes the revision
// of a Deployment and of each of its ReplicaSets.
const revisionAnnotation = "deployment.kubernetes.io/revision"

// replicaSetOf returns the ReplicaSet the Deployment controller would make
// for the template of deployment of hash, at revision: owned by deployment,
// with the labels of the template and the hash.
func replicaSetOf(deployment *apps.Deployment, hash, revision string) *apps.ReplicaSet {
	template := deployment.Spec.Template.DeepCopy()
	template.Labels[apps.DefaultDeploymentUniqueLabelKey] = hash
	return &apps.ReplicaSet{
		Name:            deployment.Name + "-" + hash,
		Namespace:       deployment.Namespace,
		Labels:          template.Labels,
		Annotations:     map[string]string{revisionAnnotation: revision},
		OwnerReferences: []meta.OwnerReference{*meta.NewControllerRef(deployment, apps.SchemeGroupVersion.WithKind("Deployment"))},
		Spec: apps.ReplicaSetSpec{
			Selector: &meta.LabelSelector{MatchLabels: template.Labels},
			Template: *template,
		},
	}
}

func TestApplicationIsReconcilingUntilItsComponentsHaveRolledOut(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
			HaveField("Status", meta.ConditionTrue),
			HaveField("Reason", v1alpha1.ProgressingReason),
			HaveField("Message", HavePrefix("Rolling out web (")),
		)), "Reconciling condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())

	rollOut(t, client.ObjectKey{Namespace: ns, Name: "web"})

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(BeNil(),
			"Reconciling condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestApplicationIsReconcilingWhileAComponentFailsToApply(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	deny(t, ns, "mailer")
	app := shop(ns, AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4"), AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
			HaveField("Reason", v1alpha1.ApplyFailedReason),
			HaveField("Message", HavePrefix(`Failed to apply mailer: Deployment: deployments.apps "mailer" is forbidden`)),
		)), "Reconciling condition of the Application")
		g.Expect(app.Status.Components).To(HaveExactElements(HaveField("Name", "mailer"), HaveField("Name", "web")))
	}).WithTimeout(10 * time.Second).Should(Succeed())
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &apps.Deployment{})
}

func TestFailedApplyIsRetried(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	deny(t, ns, "mailer")
	app := shop(ns, AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4"))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	reconciler := reconcilerOn(k8s)
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).To(MatchError(ContainSubstring(`failed to apply component "mailer"`)),
		"error returned for controller-runtime to retry with backoff")
}

func TestApplicationIsStalledByAForeignDeployment(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), foreignDeployment(ns, "web", "nginx:1.26"))).To(Succeed())
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	conflict := `Deployment "web" exists and the Application doesn't control it`

	eventuallyStalled(t, app, conflict)

	g.Expect(app.Status.Components).To(HaveExactElements(
		v1alpha1.ComponentStatus{Name: "web", Ready: false, Message: conflict},
	))
}

func TestConflictIsRecordedOnlyOnce(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), foreignDeployment(ns, "web", "nginx:1.26"))).To(Succeed())
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyStalled(t, app, `Deployment "web" exists and the Application doesn't control it`)

	recorder := record.NewFakeRecorder(1)
	reconciler := &application.Reconciler{Client: k8s, Recorder: recorder}
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(recorder.Events).NotTo(Receive(), "event on a conflict the status already reports")
}

func TestApplicationIsStalledByAForeignService(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	g.Expect(k8s.Create(t.Context(), foreignService(ns, "web"))).To(Succeed())
	app := shop(ns, AComponent.ThatIs(Exposed))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	conflict := `Service "web" exists and the Application doesn't control it`

	eventuallyStalled(t, app, conflict)

	g.Expect(app.Status.Components).To(HaveExactElements(
		v1alpha1.ComponentStatus{Name: "web", Ready: false, Message: conflict},
	))
}

func TestComponentIsDeployedOnceTheForeignDeploymentIsGone(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignDeployment(ns, "web", "nginx:1.26")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyStalled(t, app, `Deployment "web" exists and the Application doesn't control it`)
	settle(t, app)

	g.Expect(k8s.Delete(t.Context(), foreign)).To(Succeed())

	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKeyFromObject(foreign), &deployment)
	g.Expect(deployment.OwnerReferences).To(HaveExactElements(HaveField("Name", "shop")))
}

func TestComponentIsExposedOnceTheForeignServiceIsGone(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignService(ns, "web")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())
	app := shop(ns, AComponent.ThatIs(Exposed))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyStalled(t, app, `Service "web" exists and the Application doesn't control it`)
	settle(t, app)

	g.Expect(k8s.Delete(t.Context(), foreign)).To(Succeed())

	var service core.Service
	eventuallyGet(t, client.ObjectKeyFromObject(foreign), &service)
	g.Expect(service.OwnerReferences).To(HaveExactElements(HaveField("Name", "shop")))
}

func TestComponentIsDeployedOnceTheOtherApplicationIsGone(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	blog := blog(ns)
	g.Expect(k8s.Create(t.Context(), blog)).To(Succeed())
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyStalled(t, app, `Deployment "web" exists and the Application doesn't control it`)
	settle(t, app)

	g.Expect(k8s.Delete(t.Context(), blog)).To(Succeed())
	// Envtest has no garbage collector to delete it with its owner
	g.Expect(k8s.Delete(t.Context(), &deployment)).To(Succeed())

	eventuallyGet(t, client.ObjectKeyFromObject(&deployment), &deployment)
	g.Expect(deployment.OwnerReferences).To(HaveExactElements(HaveField("Name", "shop")))
}

func TestDeploymentOfARemovedComponentIsRemoved(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api")
	app := shop(ns, web, api)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &apps.Deployment{})
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "api"}, &apps.Deployment{})

	change(t, app, web)

	eventuallyOnly(t, ns, &apps.DeploymentList{}, "web")
}

// change replaces the components of app, as applying it again would. It
// sends only that change, as Kogg may write the status meanwhile.
func change(t *testing.T, app *v1alpha1.Application, components ...Order[v1alpha1.Component]) {
	t.Helper()
	applied := app.DeepCopy()
	app.Spec.Components = Mint(AListOf(components...))
	NewWithT(t).Expect(k8s.Patch(t.Context(), app, client.MergeFrom(applied))).To(Succeed())
}

func TestUnchangedComponentIsLeftAsItIs(t *testing.T) {
	g := NewWithT(t)
	web := Mint(AComponent)
	app := shop(newNamespace(t), TheSame(web))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	expectLeftAsItIs(t, app, web)
}

func TestUnchangedComponentWithEverySettingIsLeftAsItIs(t *testing.T) {
	g := NewWithT(t)
	web := Mint(AComponent.ThatIs(FullySet))
	app := shop(newNamespace(t), TheSame(web))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	expectLeftAsItIs(t, app, web)
}

// expectLeftAsItIs checks that Kogg writes nothing to the Deployment of
// component c of app when it reconciles app again, here because a component
// was added.
func expectLeftAsItIs(t *testing.T, app *v1alpha1.Application, c v1alpha1.Component) {
	t.Helper()
	g := NewWithT(t)
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: app.Namespace, Name: c.Name}, &deployment)
	unchanged := deployment.ResourceVersion

	mailer := AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4")
	change(t, app, TheSame(c), mailer)
	eventuallyOnly(t, app.Namespace, &apps.DeploymentList{}, c.Name, "mailer")
	eventuallyReady(t, app, meta.ConditionFalse)

	expectSame(t, &deployment)
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(&deployment), &deployment)).To(Succeed())
	g.Expect(deployment.ResourceVersion).To(Equal(unchanged), "resource version of %s: nothing wrote to it", c.Name)
}

func TestNothingIsLeftOfTheReadinessProbeAComponentHadBefore(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web := client.ObjectKey{Namespace: ns, Name: "web"}
	app := shop(ns, AComponent.ThatHas(Probes, readiness(v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/", Port: 80}})))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyProbed(t, web, HaveField("ProbeHandler", core.ProbeHandler{
		HTTPGet: &core.HTTPGetAction{Path: "/", Port: intstr.FromInt32(80), Scheme: core.URISchemeHTTP},
	}))

	change(t, app, AComponent.ThatHas(Probes, readiness(v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 80}})))
	eventuallyProbed(t, web, HaveField("ProbeHandler", core.ProbeHandler{
		TCPSocket: &core.TCPSocketAction{Port: intstr.FromInt32(80)},
	}))

	change(t, app, AComponent)
	eventuallyProbed(t, web, BeNil())
}

// readiness returns the probes of a component that has only probe p, as its
// readiness probe.
func readiness(p v1alpha1.Probe) *v1alpha1.Probes {
	return &v1alpha1.Probes{Readiness: &p}
}

// eventuallyProbed waits until the readiness probe of the container of the
// Deployment of key matches expected.
func eventuallyProbed(t *testing.T, key client.ObjectKey, expected types.GomegaMatcher) {
	t.Helper()
	NewWithT(t).Eventually(func(g Gomega) {
		var deployment apps.Deployment
		g.Expect(k8s.Get(t.Context(), key, &deployment)).To(Succeed())
		g.Expect(deployment.Spec.Template.Spec.Containers[0].ReadinessProbe).To(expected)
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

func TestServiceOfARemovedComponentIsRemoved(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent.ThatIs(Exposed), AComponent.ThatHas(Name, "api").AndIs(Exposed)
	app := shop(ns, web, api)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyOnly(t, ns, &core.ServiceList{}, "web", "api")

	change(t, app, web)

	eventuallyOnly(t, ns, &core.ServiceList{}, "web")
}

func TestServiceGoesWithThePortsOfItsComponent(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent.ThatIs(Exposed))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyOnly(t, ns, &core.ServiceList{}, "web")
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)

	change(t, app, AComponent)

	eventuallyOnly(t, ns, &core.ServiceList{})
	expectSame(t, &deployment)
}

func TestServiceComesBackWithThePortsOfItsComponent(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent.ThatIs(Exposed))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyOnly(t, ns, &core.ServiceList{}, "web")
	change(t, app, AComponent)
	eventuallyOnly(t, ns, &core.ServiceList{})

	change(t, app, AComponent.ThatIs(Exposed))

	var service core.Service
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &service)
	eventuallyReady(t, app, meta.ConditionFalse)
	settle(t, app)
	expectSame(t, &service)
}

func TestChangeUndoneBeforeItIsReconciledKeepsTheSameResources(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api").AndIs(Exposed)
	app := Mint(AnApplication.ThatHas(AppName, unwatched).AndHas(Namespace, ns).AndHas(Components, AListOf(web, api)))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	reconcile(t, app)
	var deployment apps.Deployment
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "api"}, &deployment)).To(Succeed())
	var service core.Service
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "api"}, &service)).To(Succeed())

	change(t, app, web)
	change(t, app, web, api)
	reconcile(t, app)

	expectSame(t, &deployment)
	expectSame(t, &service)
}

func TestComponentPutBackWhileKoggReconcilesKeepsTheSameResources(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api").AndIs(Exposed)
	app := Mint(AnApplication.ThatHas(AppName, unwatched).AndHas(Namespace, ns).AndHas(Components, AListOf(web, api)))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	reconcile(t, app)
	var deployment apps.Deployment
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "api"}, &deployment)).To(Succeed())
	var service core.Service
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "api"}, &service)).To(Succeed())
	change(t, app, web)

	putBack := func() { change(t, app, web, api) }
	reconciler := reconcilerOn(&meanwhile{Client: k8s, happens: putBack})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	expectSame(t, &deployment)
	expectSame(t, &service)
}

func TestNothingIsRemovedForAnApplicationReplacedMeanwhile(t *testing.T) {
	g := NewWithT(t)
	app, leftover := withLeftover(t)

	// Changed once as app was, so that both are at the same generation
	replacement := Mint(AnApplication.ThatHas(AppName, app.Name).AndHas(Namespace, app.Namespace).
		AndHas(Components, AListOf(AComponent)))
	replace := func() {
		g.Expect(k8s.Delete(t.Context(), app)).To(Succeed())
		g.Expect(k8s.Create(t.Context(), replacement)).To(Succeed())
		change(t, replacement, AComponent, AComponent.ThatHas(Name, leftover.Name))
	}
	reconciler := reconcilerOn(&meanwhile{Client: k8s, happens: replace})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(replacement.Generation).To(Equal(app.Generation), "generation of the replacement")
	expectSame(t, leftover)
}

func TestNothingIsRemovedForAnApplicationDeletedMeanwhile(t *testing.T) {
	g := NewWithT(t)
	app, leftover := withLeftover(t)

	remove := func() { g.Expect(k8s.Delete(t.Context(), app)).To(Succeed()) }
	reconciler := reconcilerOn(&meanwhile{Client: k8s, happens: remove})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	expectSame(t, leftover)
}

func TestNothingIsRemovedWhenTheApplicationCannotBeReadAgain(t *testing.T) {
	g := NewWithT(t)
	app, leftover := withLeftover(t)

	reconciler := &application.Reconciler{Client: k8s, APIReader: unreachable{}}
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).To(MatchError(ContainSubstring("failed to read the Application again")))
	expectSame(t, leftover)
}

func TestApplicationWithoutLeftoversIsNotReadAgain(t *testing.T) {
	g := NewWithT(t)
	app := Mint(AnApplication.ThatHas(AppName, unwatched).AndHas(Namespace, newNamespace(t)).
		AndHas(Components, AListOf(AComponent)))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	reconciler := &application.Reconciler{Client: k8s, APIReader: unreachable{}}
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
}

// withLeftover returns an unwatched Application that lost its component api,
// at its second generation, and the Deployment of api, which is then a
// leftover still to be removed.
func withLeftover(t *testing.T) (*v1alpha1.Application, *apps.Deployment) {
	t.Helper()
	g := NewWithT(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api")
	app := Mint(AnApplication.ThatHas(AppName, unwatched).AndHas(Namespace, newNamespace(t)).
		AndHas(Components, AListOf(web, api)))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	reconcile(t, app)
	var leftover apps.Deployment
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: app.Namespace, Name: "api"}, &leftover)).To(Succeed())
	change(t, app, web)
	return app, &leftover
}

// unreachable is an API server that can't be reached.
type unreachable struct {
	client.Reader
}

func (unreachable) Get(context.Context, client.ObjectKey, client.Object, ...client.GetOption) error {
	return errors.New("connection refused")
}

// meanwhile is a client for which something happens once, just after an
// Application is read for the first time: what was read is then out of date.
type meanwhile struct {
	client.Client
	happens func()
	once    sync.Once
}

func (m *meanwhile) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	err := m.Client.Get(ctx, key, obj, opts...)
	if _, ok := obj.(*v1alpha1.Application); ok {
		m.once.Do(m.happens)
	}
	return err
}

// reconcilerOn returns a reconciler for a test to run itself, which reads and
// writes through c in place of the cache.
func reconcilerOn(c client.Client) *application.Reconciler {
	return &application.Reconciler{Client: c, APIReader: k8s}
}

// reconcile reconciles app once, as the running controller would. The app is
// unwatched, so that nothing else reconciles it.
func reconcile(t *testing.T, app *v1alpha1.Application) {
	t.Helper()
	reconciler := reconcilerOn(k8s)
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})
	NewWithT(t).Expect(err).NotTo(HaveOccurred())
}

func TestResourceWithKoggLabelsButNoOwnerIsNotRemoved(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	foreign := foreignDeployment(ns, "api", "nginx:1.26")
	foreign.Labels = map[string]string{v1alpha1.ApplicationLabel: "shop", v1alpha1.ComponentLabel: "api"}
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())

	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)
	settle(t, app)

	eventuallyOnly(t, ns, &apps.DeploymentList{}, "web", "api")
}

func TestLeftoverBeingDeletedIsNotDeletedAgain(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api")
	app := shop(ns, web, api)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	var leftover apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "api"}, &leftover)
	keepOnceDeleted(t, &leftover)
	change(t, app, web)
	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(&leftover), &leftover)).To(Succeed())
		g.Expect(leftover.DeletionTimestamp).NotTo(BeNil(), "deletion timestamp of the leftover")
	}).WithTimeout(10 * time.Second).Should(Succeed())

	recorded := &deletions{Client: k8s}
	reconciler := reconcilerOn(recorded)
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(recorded.names).To(BeEmpty(), "resources deleted")
}

// keepOnceDeleted adds a finalizer to resource, which then stays once
// deleted, marked for deletion.
func keepOnceDeleted(t *testing.T, resource client.Object) {
	t.Helper()
	created := resource.DeepCopyObject().(client.Object)
	resource.SetFinalizers([]string{"example.com/keep"})
	NewWithT(t).Expect(k8s.Patch(t.Context(), resource, client.MergeFrom(created))).To(Succeed())
}

// deletions is a client that records the names of the resources it deletes.
type deletions struct {
	client.Client
	names []string
}

func (d *deletions) Delete(ctx context.Context, resource client.Object, opts ...client.DeleteOption) error {
	d.names = append(d.names, resource.GetName())
	return d.Client.Delete(ctx, resource, opts...)
}

func TestLeftoverHandedOverSinceItWasReadIsLeftAlone(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent, AComponent.ThatHas(Name, "api"))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	var leftover apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "api"}, &leftover)
	eventuallyReady(t, app, meta.ConditionFalse)
	settle(t, app)

	reconciler := reconcilerOn(&handover{Client: k8s, component: "api"})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	expectSame(t, &leftover)
}

// expectSame checks that resource is still there, and is the same one: Kogg
// could have removed it, then created another of the same name.
func expectSame(t *testing.T, resource client.Object) {
	t.Helper()
	g := NewWithT(t)
	found := resource.DeepCopyObject().(client.Object)
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(resource), found)).To(Succeed())
	g.Expect(found.GetUID()).To(Equal(resource.GetUID()), "UID of %s", resource.GetName())
}

// handover is a client that reads Applications without a component, whose
// resources are then leftovers, and takes the owner of a resource away just
// before deleting it, as someone else could. Only this client misses the
// component: the controller that runs would remove the resources first.
type handover struct {
	client.Client
	component string
}

func (h *handover) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	err := h.Client.Get(ctx, key, obj, opts...)
	if app, ok := obj.(*v1alpha1.Application); ok {
		app.Spec.Components = slices.DeleteFunc(app.Spec.Components, func(c v1alpha1.Component) bool { return c.Name == h.component })
	}
	return err
}

func (h *handover) Delete(ctx context.Context, resource client.Object, opts ...client.DeleteOption) error {
	owned := resource.DeepCopyObject().(client.Object)
	handedOver := resource.DeepCopyObject().(client.Object)
	handedOver.SetOwnerReferences(nil)
	if err := h.Patch(ctx, handedOver, client.MergeFrom(owned)); err != nil {
		return err
	}
	return h.Client.Delete(ctx, resource, opts...)
}

func TestLeftoverStaysWhileAComponentHasAConflict(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	var leftover apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &leftover)
	g.Expect(k8s.Create(t.Context(), foreignDeployment(ns, "frontend", "nginx:1.26"))).To(Succeed())

	change(t, app, AComponent.ThatHas(Name, "frontend"))
	eventuallyStalled(t, app, `Deployment "frontend" exists and the Application doesn't control it`)
	settle(t, app)

	expectSame(t, &leftover)
}

func TestLeftoverGoesOnceTheConflictIsGone(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	eventuallyOnly(t, ns, &apps.DeploymentList{}, "web")
	foreign := foreignDeployment(ns, "frontend", "nginx:1.26")
	g.Expect(k8s.Create(t.Context(), foreign)).To(Succeed())
	change(t, app, AComponent.ThatHas(Name, "frontend"))
	eventuallyStalled(t, app, `Deployment "frontend" exists and the Application doesn't control it`)
	settle(t, app)
	eventuallyOnly(t, ns, &apps.DeploymentList{}, "web", "frontend")

	g.Expect(k8s.Delete(t.Context(), foreign)).To(Succeed())

	eventuallyOnly(t, ns, &apps.DeploymentList{}, "frontend")
}

func TestLeftoverStaysWhileAComponentFailsToApply(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	var leftover apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &leftover)
	deny(t, ns, "frontend")

	change(t, app, AComponent.ThatHas(Name, "frontend"))
	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
			HaveField("Reason", v1alpha1.ApplyFailedReason),
		), "Reconciling condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())

	expectSame(t, &leftover)
}

func TestComponentOfAnUnknownTypeFailsAloneAndKeepsItsResources(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	db := AComponent.ThatHas(Name, "db").AndIs(Exposed)
	app := Mint(AnApplication.ThatHas(AppName, unwatched).AndHas(Namespace, ns).AndHas(Components, AListOf(db)))
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	reconcile(t, app)
	var service core.Service
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "db"}, &service)).To(Succeed())
	change(t, app, db, AComponent)

	reconciler := reconcilerOn(&newerType{Client: k8s, component: "db"})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).To(MatchError(ContainSubstring(`unknown type "imaginary"`)))
	g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
	g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(
		HaveField("Message", `Failed to apply db: unknown type "imaginary"`),
	), "Reconciling condition of the Application")
	g.Expect(k8s.Get(t.Context(), client.ObjectKey{Namespace: ns, Name: "web"}, &apps.Deployment{})).To(Succeed())
	expectSame(t, &service)
}

// newerType is a client that reads Applications with a component of a type
// Kogg doesn't know, as one deployed by a newer Kogg before a rollback. The
// API server would refuse to store it.
type newerType struct {
	client.Client
	component string
}

func (n *newerType) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	err := n.Client.Get(ctx, key, obj, opts...)
	if app, ok := obj.(*v1alpha1.Application); ok {
		for i := range app.Spec.Components {
			if app.Spec.Components[i].Name == n.component {
				app.Spec.Components[i].Type = "imaginary"
			}
		}
	}
	return err
}

// eventuallyOnly waits until the resources of the kind of list in namespace
// ns are those named, and no others.
func eventuallyOnly(t *testing.T, ns string, list client.ObjectList, names ...string) {
	t.Helper()
	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(k8s.List(t.Context(), list, client.InNamespace(ns))).To(Succeed())
		found := []string{}
		g.Expect(apimeta.EachListItem(list, func(item runtime.Object) error {
			found = append(found, item.(client.Object).GetName())
			return nil
		})).To(Succeed())
		g.Expect(found).To(ConsistOf(names))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

// settling is how long app must stay unwritten for settle: far longer than a
// reconcile takes to write a status. For Consistently, Gomega's timeout is
// this duration to watch, not a deadline.
const settling = time.Second

// settle waits until Kogg is done with app: writing its status reconciles
// it once more, which could pass for what a test expects to wake it.
func settle(t *testing.T, app *v1alpha1.Application) {
	t.Helper()
	settled := app.ResourceVersion
	NewWithT(t).Consistently(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(app.ResourceVersion).To(Equal(settled), "resource version of the Application")
	}).WithTimeout(settling).Should(Succeed())
}

// deny makes the API server refuse the Deployment name in namespace ns, as
// a policy of the cluster would, and waits until it does: a policy takes a
// moment to be enforced.
func deny(t *testing.T, ns, name string) {
	t.Helper()
	g := NewWithT(t)
	addPolicy(t, ns, fmt.Sprintf("!(object.metadata.namespace == %q && object.metadata.name == %q)", ns, name),
		admission.Create, admission.Update)

	labels := map[string]string{"app": name}
	deployment := &apps.Deployment{
		Name: name, Namespace: ns,
		Spec: apps.DeploymentSpec{
			Selector: &meta.LabelSelector{MatchLabels: labels},
			Template: core.PodTemplateSpec{
				Labels: labels,
				Spec:   core.PodSpec{Containers: []core.Container{{Name: name, Image: "registry.example.com/denied:0"}}},
			},
		},
	}
	g.Eventually(func() error { return k8s.Create(t.Context(), deployment.DeepCopy(), client.DryRunAll) }).
		WithTimeout(10 * time.Second).Should(MatchError(ContainSubstring("denied by the test")))
}

// denyRemoval makes the API server refuse to delete the Deployment name in
// namespace ns, and waits until it does. It returns a function that allows
// it again.
func denyRemoval(t *testing.T, ns, name string) (allow func()) {
	t.Helper()
	allow = addPolicy(t, ns, fmt.Sprintf("!(request.namespace == %q && request.name == %q)", ns, name), admission.Delete)

	deployment := &apps.Deployment{Name: name, Namespace: ns}
	NewWithT(t).Eventually(func() error { return k8s.Delete(t.Context(), deployment, client.DryRunAll) }).
		WithTimeout(10 * time.Second).Should(MatchError(ContainSubstring("denied by the test")))
	return allow
}

// addPolicy adds a policy that denies these operations on Deployments unless
// expression is true, for the time of the test. It is named after namespace
// ns. It returns a function that removes the policy earlier.
func addPolicy(t *testing.T, ns, expression string, operations ...admission.OperationType) (remove func()) {
	t.Helper()
	g := NewWithT(t)
	policy := &admission.ValidatingAdmissionPolicy{
		Name: "deny-" + ns,
		Spec: admission.ValidatingAdmissionPolicySpec{
			MatchConstraints: &admission.MatchResources{ResourceRules: []admission.NamedRuleWithOperations{{
				Operations:  operations,
				APIGroups:   []string{"apps"},
				APIVersions: []string{"v1"},
				Resources:   []string{"deployments"},
			}}},
			Validations: []admission.Validation{{Expression: expression, Message: "denied by the test"}},
		},
	}
	binding := &admission.ValidatingAdmissionPolicyBinding{
		Name: "deny-" + ns,
		Spec: admission.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        policy.Name,
			ValidationActions: []admission.ValidationAction{admission.Deny},
		},
	}
	g.Expect(k8s.Create(t.Context(), policy)).To(Succeed())
	g.Expect(k8s.Create(t.Context(), binding)).To(Succeed())
	remove = func() {
		_ = k8s.Delete(context.Background(), binding)
		_ = k8s.Delete(context.Background(), policy)
	}
	t.Cleanup(remove)
	return remove
}

func TestApplicationIsNotReadyUntilItsLeftoversAreRemoved(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	web, api := AComponent, AComponent.ThatHas(Name, "api")
	app := shop(ns, web, api)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	rollOut(t, client.ObjectKey{Namespace: ns, Name: "web"})
	rollOut(t, client.ObjectKey{Namespace: ns, Name: "api"})
	eventuallyReady(t, app, meta.ConditionTrue)
	allow := denyRemoval(t, ns, "api")

	change(t, app, web)

	g.Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReconcilingCondition)).To(HaveValue(And(
			HaveField("Reason", v1alpha1.RemoveFailedReason),
			HaveField("Message", HavePrefix(`Failed to remove Deployment "api": deployments.apps "api" is forbidden`)),
		)), "Reconciling condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())
	eventuallyReady(t, app, meta.ConditionFalse)

	allow()

	eventuallyOnly(t, ns, &apps.DeploymentList{}, "web")
	eventuallyReady(t, app, meta.ConditionTrue)
}

func TestStatusIsWrittenOnlyWhenItChanges(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	rollOut(t, client.ObjectKey{Namespace: ns, Name: "web"})
	eventuallyReady(t, app, meta.ConditionTrue)
	written := app.ResourceVersion

	g.Consistently(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(app.ResourceVersion).To(Equal(written))
	}).WithTimeout(2 * time.Second).Should(Succeed())
}

func TestApplicationDeletedBeforeItsStatusIsWrittenIsNoFailure(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())

	reconciler := reconcilerOn(&deletedOnceRead{Client: k8s})
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
}

// deletedOnceRead is a client that deletes an Application as soon as it has
// read it, as someone else could. It reads it without its status, which is
// then still to be written: the controller that runs may have written it
// already.
type deletedOnceRead struct {
	client.Client
}

func (d *deletedOnceRead) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if err := d.Client.Get(ctx, key, obj, opts...); err != nil {
		return err
	}
	app, ok := obj.(*v1alpha1.Application)
	if !ok {
		return nil
	}
	app.Status = v1alpha1.ApplicationStatus{}
	return d.Delete(ctx, app.DeepCopy())
}

func TestApplicationIsLeftAloneOnceItsNamespaceIsBeingDeleted(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)
	// Envtest has no namespace controller: the namespace stays terminating,
	// and no garbage collector, so the Deployment goes by hand, before its
	// Application, as it may when a namespace is deleted
	g.Expect(k8s.Delete(t.Context(), &core.Namespace{Name: ns})).To(Succeed())
	g.Expect(k8s.Delete(t.Context(), &deployment)).To(Succeed())

	reconciler := reconcilerOn(k8s)
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
}

func TestApplicationBeingDeletedCreatesNothing(t *testing.T) {
	g := NewWithT(t)
	ns := newNamespace(t)
	app := shop(ns, AComponent)
	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
	// As deleting it in the foreground does, until its resources are gone
	keepOnceDeleted(t, app)
	var deployment apps.Deployment
	eventuallyGet(t, client.ObjectKey{Namespace: ns, Name: "web"}, &deployment)
	g.Expect(k8s.Delete(t.Context(), app)).To(Succeed())
	// Leave the controller that runs the time to see it
	g.Consistently(func() error { return k8s.Get(t.Context(), client.ObjectKeyFromObject(&deployment), &deployment) }).
		WithTimeout(time.Second).Should(Succeed())

	// Envtest has no garbage collector to delete it
	g.Expect(k8s.Delete(t.Context(), &deployment)).To(Succeed())
	reconciler := reconcilerOn(k8s)
	_, err := reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})

	g.Expect(err).NotTo(HaveOccurred())
	eventuallyOnly(t, ns, &apps.DeploymentList{})
}

// eventuallyReady waits until the Ready condition of app has status, for
// its latest generation, and reads app.
func eventuallyReady(t *testing.T, app *v1alpha1.Application, status meta.ConditionStatus) {
	t.Helper()
	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
			HaveField("Status", status),
			HaveField("ObservedGeneration", app.Generation),
		)))
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

// eventuallyStalled waits until app is stalled by conflict, as of its latest
// generation, and leaves in app what it read.
func eventuallyStalled(t *testing.T, app *v1alpha1.Application, conflict string) {
	t.Helper()
	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(k8s.Get(t.Context(), client.ObjectKeyFromObject(app), app)).To(Succeed())
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, v1alpha1.StalledCondition)).To(HaveValue(And(
			HaveField("Status", meta.ConditionTrue),
			HaveField("Reason", v1alpha1.ResourceConflictReason),
			HaveField("Message", conflict),
			HaveField("ObservedGeneration", app.Generation),
		)), "Stalled condition of the Application")
	}).WithTimeout(10 * time.Second).Should(Succeed())
}

// run stands for the kubelet, which envtest doesn't run: it creates the pod
// in namespace ns, labelled as a pod of the component of shop besides its
// own labels, then writes its status.
func run(t *testing.T, ns, component string, pod core.Pod) {
	t.Helper()
	g := NewWithT(t)
	pod.Namespace = ns
	labels := map[string]string{v1alpha1.ApplicationLabel: "shop", v1alpha1.ComponentLabel: component}
	maps.Copy(labels, pod.Labels)
	pod.Labels = labels
	status := pod.Status
	g.Expect(k8s.Create(t.Context(), &pod)).To(Succeed())
	pod.Status = status
	g.Expect(k8s.Status().Update(t.Context(), &pod)).To(Succeed())
}

// rollOut writes the status the Deployment controller would once every
// replica of the Deployment runs its latest template and is available:
// envtest has no Deployment controller.
func rollOut(t *testing.T, key client.ObjectKey) {
	t.Helper()
	var deployment apps.Deployment
	eventuallyGet(t, key, &deployment)
	replicas := *deployment.Spec.Replicas
	deployment.Status = apps.DeploymentStatus{
		ObservedGeneration: deployment.Generation,
		Replicas:           replicas,
		UpdatedReplicas:    replicas,
		ReadyReplicas:      replicas,
		AvailableReplicas:  replicas,
	}
	NewWithT(t).Expect(k8s.Status().Update(t.Context(), &deployment)).To(Succeed())
}
