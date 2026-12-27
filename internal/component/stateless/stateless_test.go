package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/stateless"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestDeploymentIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent.ThatHas(Name, "mailer")))

	g.Expect(d.Name).To(HaveValue(Equal("mailer")))
	g.Expect(d.Namespace).To(HaveValue(Equal("demo")))
}

func TestDeploymentRunsTheImageWithItsReplicas(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Name, "mailer").
		AndHas(Image, "registry.example.com/mailer:1.4").
		AndHas(Replicas, 2)

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
	g.Expect(d.Spec.Template.Spec.Containers).To(HaveExactElements(
		HaveField("Image", HaveValue(Equal("registry.example.com/mailer:1.4"))),
	))
	g.Expect(d.Spec.Template.Spec.Containers[0].Name).To(HaveValue(Equal("mailer")))
}

func TestDeploymentLeavesReplicasToKubernetesWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Replicas).To(BeNil())
}

func TestDeploymentAndItsPodsAreLabelled(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	labels := map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "web",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}
	g.Expect(d.Labels).To(Equal(labels))
	g.Expect(d.Spec.Template.Labels).To(Equal(labels))
}

func TestDeploymentSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Selector.MatchLabels).To(Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "web",
	}))
}

func TestContainerHasTheEnvironmentOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{
		{Name: "SMTP_HOST", Value: new("smtp.example.com")},
		{Name: "SMTP_PORT", Value: new("587")},
	})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("SMTP_HOST"))), HaveField("Value", HaveValue(Equal("smtp.example.com")))),
		And(HaveField("Name", HaveValue(Equal("SMTP_PORT"))), HaveField("Value", HaveValue(Equal("587")))),
	))
}

func TestContainerHasAnEmptyVariableWhenItsValueIsEmpty(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{{Name: "SMTP_USER", Value: new("")}})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("SMTP_USER"))), HaveField("Value", HaveValue(BeEmpty()))),
	))
}

func TestContainerTakesTheValueOfAVariableFromASecret(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{
		{Name: "SMTP_PASSWORD", From: &v1alpha1.ValueSource{Secret: "smtp-credentials", Key: "password"}},
	})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(HaveExactElements(
		And(
			HaveField("Name", HaveValue(Equal("SMTP_PASSWORD"))),
			HaveField("Value", BeNil()),
			HaveField("ValueFrom.SecretKeyRef.Name", HaveValue(Equal("smtp-credentials"))),
			HaveField("ValueFrom.SecretKeyRef.Key", HaveValue(Equal("password"))),
		),
	))
}

func TestContainerTakesTheValueOfAVariableFromAConfigMap(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{
		{Name: "SMTP_HOST", From: &v1alpha1.ValueSource{ConfigMap: "smtp-settings", Key: "host"}},
	})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(HaveExactElements(
		And(
			HaveField("Name", HaveValue(Equal("SMTP_HOST"))),
			HaveField("Value", BeNil()),
			HaveField("ValueFrom.SecretKeyRef", BeNil()),
			HaveField("ValueFrom.ConfigMapKeyRef.Name", HaveValue(Equal("smtp-settings"))),
			HaveField("ValueFrom.ConfigMapKeyRef.Key", HaveValue(Equal("host"))),
		),
	))
}

func TestContainerHasNoEnvironmentWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(BeEmpty())
}

func TestContainerRunsTheCommandAndTheArgumentsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Command, []string{"/bin/mailer", "serve"}).
		AndHas(Args, []string{"--verbose"})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Command).To(HaveExactElements("/bin/mailer", "serve"))
	g.Expect(d.Spec.Template.Spec.Containers[0].Args).To(HaveExactElements("--verbose"))
}

func TestContainerRunsTheCommandWithoutArgumentsWhenGivenAlone(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Command, []string{"/bin/mailer", "serve"})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Command).To(HaveExactElements("/bin/mailer", "serve"))
	g.Expect(d.Spec.Template.Spec.Containers[0].Args).To(BeEmpty())
}

func TestContainerPassesTheArgumentsToTheCommandOfTheImageWhenGivenAlone(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Args, []string{"--verbose"})

	d := stateless.Deployment("shop", "demo", Mint(mailer))

	g.Expect(d.Spec.Template.Spec.Containers[0].Command).To(BeEmpty())
	g.Expect(d.Spec.Template.Spec.Containers[0].Args).To(HaveExactElements("--verbose"))
}

func TestContainerRunsTheCommandOfTheImageWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Template.Spec.Containers[0].Command).To(BeEmpty())
	g.Expect(d.Spec.Template.Spec.Containers[0].Args).To(BeEmpty())
}

func TestContainerIsReadyWhenItAnswersARequest(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/healthz", Port: 8080}},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	probe := d.Spec.Template.Spec.Containers[0].ReadinessProbe
	g.Expect(probe).NotTo(BeNil())
	g.Expect(probe.HTTPGet.Path).To(HaveValue(Equal("/healthz")))
	g.Expect(probe.HTTPGet.Port.IntValue()).To(Equal(8080))
}

func TestContainerIsReadyWhenItAcceptsAConnection(t *testing.T) {
	g := NewWithT(t)

	database := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 5432}},
	})

	d := stateless.Deployment("shop", "demo", Mint(database))

	probe := d.Spec.Template.Spec.Containers[0].ReadinessProbe
	g.Expect(probe.HTTPGet).To(BeNil())
	g.Expect(probe.TCPSocket).NotTo(BeNil())
	g.Expect(probe.TCPSocket.Port.IntValue()).To(Equal(5432))
}

func TestContainerIsReadyWhenACommandSucceeds(t *testing.T) {
	g := NewWithT(t)

	database := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{Command: []string{"pg_isready", "--quiet"}},
	})

	d := stateless.Deployment("shop", "demo", Mint(database))

	probe := d.Spec.Template.Spec.Containers[0].ReadinessProbe
	g.Expect(probe.HTTPGet).To(BeNil())
	g.Expect(probe.TCPSocket).To(BeNil())
	g.Expect(probe.Exec).NotTo(BeNil())
	g.Expect(probe.Exec.Command).To(HaveExactElements("pg_isready", "--quiet"))
}

func TestContainerHasNoReadinessProbeWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent))

	g.Expect(d.Spec.Template.Spec.Containers[0].ReadinessProbe).To(BeNil())
}

func TestContainerHasNoReadinessProbeWhenProbesAreEmpty(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent.ThatHas(Probes, &v1alpha1.Probes{})))

	g.Expect(d.Spec.Template.Spec.Containers[0].ReadinessProbe).To(BeNil())
}

func TestContainerIsAliveWhileItAnswersARequest(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/alive", Port: 8080}},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	probe := d.Spec.Template.Spec.Containers[0].LivenessProbe
	g.Expect(probe).NotTo(BeNil())
	g.Expect(probe.HTTPGet.Path).To(HaveValue(Equal("/alive")))
	g.Expect(probe.HTTPGet.Port.IntValue()).To(Equal(8080))
}

func TestContainerIsFirstCheckedAfterTheInitialDelayOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, InitialDelay: Lasting("1m")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	g.Expect(d.Spec.Template.Spec.Containers[0].LivenessProbe.InitialDelaySeconds).To(HaveValue(BeEquivalentTo(60)))
}

func TestContainerIsCheckedAtThePeriodOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Period: Lasting("2m")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	g.Expect(d.Spec.Template.Spec.Containers[0].LivenessProbe.PeriodSeconds).To(HaveValue(BeEquivalentTo(120)))
}

func TestCheckFailsAfterTheTimeoutOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Timeout: Lasting("1m")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	g.Expect(d.Spec.Template.Spec.Containers[0].LivenessProbe.TimeoutSeconds).To(HaveValue(BeEquivalentTo(60)))
}

func TestProbeFailsAfterItsNumberOfFailures(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Failures: new(int32(5))},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	g.Expect(d.Spec.Template.Spec.Containers[0].LivenessProbe.FailureThreshold).To(HaveValue(BeEquivalentTo(5)))
}

func TestProbeLeavesItsTimingToKubernetesWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	probe := d.Spec.Template.Spec.Containers[0].LivenessProbe
	g.Expect(probe.InitialDelaySeconds).To(BeNil())
	g.Expect(probe.PeriodSeconds).To(BeNil())
	g.Expect(probe.TimeoutSeconds).To(BeNil())
	g.Expect(probe.FailureThreshold).To(BeNil())
}

func TestContainerRequestsTheCPUOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		CPU: &v1alpha1.Allowance{Request: Amount("100m")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	requirements := d.Spec.Template.Spec.Containers[0].Resources
	g.Expect(requirements).NotTo(BeNil())
	g.Expect(requirements.Requests.Cpu().String()).To(Equal("100m"))
}

func TestContainerIsLimitedToTheCPUOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		CPU: &v1alpha1.Allowance{Limit: Amount("2")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	requirements := d.Spec.Template.Spec.Containers[0].Resources
	g.Expect(requirements.Limits).NotTo(BeNil())
	g.Expect(requirements.Limits.Cpu().String()).To(Equal("2"))
	g.Expect(requirements.Requests).To(BeNil())
}

func TestContainerRequestsTheMemoryOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		Memory: &v1alpha1.Allowance{Request: Amount("64Mi")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	requirements := d.Spec.Template.Spec.Containers[0].Resources
	g.Expect(requirements.Requests).NotTo(BeNil())
	g.Expect(requirements.Requests.Memory().String()).To(Equal("64Mi"))
	g.Expect(requirements.Limits).To(BeNil())
}

func TestContainerIsLimitedToTheMemoryOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		Memory: &v1alpha1.Allowance{Limit: Amount("128Mi")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	requirements := d.Spec.Template.Spec.Containers[0].Resources
	g.Expect(requirements.Limits).NotTo(BeNil())
	g.Expect(requirements.Limits.Memory().String()).To(Equal("128Mi"))
	g.Expect(requirements.Requests).To(BeNil())
}

func TestContainerHasTheRequestsAndTheLimitsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		CPU:    &v1alpha1.Allowance{Request: Amount("250m"), Limit: Amount("1")},
		Memory: &v1alpha1.Allowance{Request: Amount("64Mi"), Limit: Amount("128Mi")},
	})

	d := stateless.Deployment("shop", "demo", Mint(api))

	requirements := d.Spec.Template.Spec.Containers[0].Resources
	g.Expect(requirements.Requests.Cpu().String()).To(Equal("250m"))
	g.Expect(requirements.Requests.Memory().String()).To(Equal("64Mi"))
	g.Expect(requirements.Limits.Cpu().String()).To(Equal("1"))
	g.Expect(requirements.Limits.Memory().String()).To(Equal("128Mi"))
}

func TestContainerHasNoResourcesWhenTheyAreEmpty(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", Mint(AComponent.ThatHas(Resources, &v1alpha1.Resources{})))

	g.Expect(d.Spec.Template.Spec.Containers[0].Resources).To(BeNil())
}

func TestContainerListensOnThePortsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 8080, Name: "http"}, {Port: 9090}})

	d := stateless.Deployment("shop", "demo", Mint(api))

	g.Expect(d.Spec.Template.Spec.Containers[0].Ports).To(HaveExactElements(
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(8080))), HaveField("Name", HaveValue(Equal("http"))), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(9090))), HaveField("Name", BeNil()), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestComponentWithoutPortsIsNotExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(Mint(AComponent))).To(BeFalse())
}

func TestComponentWithPortsIsExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(Mint(AComponent.ThatIs(Exposed)))).To(BeTrue())
}

func TestServiceIsNamedAfterTheComponentAndClusterInternal(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)))

	g.Expect(s.Name).To(HaveValue(Equal("api")))
	g.Expect(s.Namespace).To(HaveValue(Equal("demo")))
	g.Expect(s.Spec.Type).To(HaveValue(BeEquivalentTo("ClusterIP")))
}

func TestServiceExposesEachPortOnTheSameNumber(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 8080, Name: "http"}, {Port: 9090, Name: "metrics"}})

	s := stateless.Service("shop", "demo", Mint(api))

	g.Expect(s.Spec.Ports).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("http"))), HaveField("Port", HaveValue(BeEquivalentTo(8080))), HaveField("TargetPort.IntVal", BeEquivalentTo(8080)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("Name", HaveValue(Equal("metrics"))), HaveField("Port", HaveValue(BeEquivalentTo(9090))), HaveField("TargetPort.IntVal", BeEquivalentTo(9090)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestServiceIsLabelledAndSelectsPodsWithKoggLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", Mint(AComponent.ThatHas(Name, "api").AndIs(Exposed)))

	g.Expect(s.Labels).To(Equal(map[string]string{
		"kogg.io/application":          "shop",
		"kogg.io/component":            "api",
		"app.kubernetes.io/managed-by": "kogg",
		"app.kubernetes.io/part-of":    "shop",
	}))
	g.Expect(s.Spec.Selector).To(Equal(map[string]string{
		"kogg.io/application": "shop",
		"kogg.io/component":   "api",
	}))
}
