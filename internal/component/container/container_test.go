package container_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/component/container"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestContainerRunsTheImageUnderTheNameOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Name, "mailer").AndHas(Image, "registry.example.com/mailer:1.4")

	c := container.Of(Mint(mailer))

	g.Expect(c.Name).To(HaveValue(Equal("mailer")))
	g.Expect(c.Image).To(HaveValue(Equal("registry.example.com/mailer:1.4")))
}

func TestContainerHasTheEnvironmentOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{
		{Name: "SMTP_HOST", Value: new("smtp.example.com")},
		{Name: "SMTP_PORT", Value: new("587")},
	})

	c := container.Of(Mint(mailer))

	g.Expect(c.Env).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("SMTP_HOST"))), HaveField("Value", HaveValue(Equal("smtp.example.com")))),
		And(HaveField("Name", HaveValue(Equal("SMTP_PORT"))), HaveField("Value", HaveValue(Equal("587")))),
	))
}

func TestContainerHasAnEmptyVariableWhenItsValueIsEmpty(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{{Name: "SMTP_USER", Value: new("")}})

	c := container.Of(Mint(mailer))

	g.Expect(c.Env).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("SMTP_USER"))), HaveField("Value", HaveValue(BeEmpty()))),
	))
}

func TestContainerTakesTheValueOfAVariableFromASecret(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Env, []v1alpha1.EnvVar{
		{Name: "SMTP_PASSWORD", From: &v1alpha1.ValueSource{Secret: "smtp-credentials", Key: "password"}},
	})

	c := container.Of(Mint(mailer))

	g.Expect(c.Env).To(HaveExactElements(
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

	c := container.Of(Mint(mailer))

	g.Expect(c.Env).To(HaveExactElements(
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

	c := container.Of(Mint(AComponent))

	g.Expect(c.Env).To(BeEmpty())
}

func TestContainerRunsTheCommandAndTheArgumentsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Command, []string{"/bin/mailer", "serve"}).
		AndHas(Args, []string{"--verbose"})

	c := container.Of(Mint(mailer))

	g.Expect(c.Command).To(HaveExactElements("/bin/mailer", "serve"))
	g.Expect(c.Args).To(HaveExactElements("--verbose"))
}

func TestContainerRunsTheCommandWithoutArgumentsWhenGivenAlone(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Command, []string{"/bin/mailer", "serve"})

	c := container.Of(Mint(mailer))

	g.Expect(c.Command).To(HaveExactElements("/bin/mailer", "serve"))
	g.Expect(c.Args).To(BeEmpty())
}

func TestContainerPassesTheArgumentsToTheCommandOfTheImageWhenGivenAlone(t *testing.T) {
	g := NewWithT(t)

	mailer := AComponent.ThatHas(Args, []string{"--verbose"})

	c := container.Of(Mint(mailer))

	g.Expect(c.Command).To(BeEmpty())
	g.Expect(c.Args).To(HaveExactElements("--verbose"))
}

func TestContainerRunsTheCommandOfTheImageWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	c := container.Of(Mint(AComponent))

	g.Expect(c.Command).To(BeEmpty())
	g.Expect(c.Args).To(BeEmpty())
}

func TestContainerIsReadyWhenItAnswersARequest(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/healthz", Port: 8080}},
	})

	c := container.Of(Mint(api))

	probe := c.ReadinessProbe
	g.Expect(probe).NotTo(BeNil())
	g.Expect(probe.HTTPGet.Path).To(HaveValue(Equal("/healthz")))
	g.Expect(probe.HTTPGet.Port.IntValue()).To(Equal(8080))
}

func TestContainerIsReadyWhenItAcceptsAConnection(t *testing.T) {
	g := NewWithT(t)

	database := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 5432}},
	})

	c := container.Of(Mint(database))

	probe := c.ReadinessProbe
	g.Expect(probe.HTTPGet).To(BeNil())
	g.Expect(probe.TCPSocket).NotTo(BeNil())
	g.Expect(probe.TCPSocket.Port.IntValue()).To(Equal(5432))
}

func TestContainerIsReadyWhenACommandSucceeds(t *testing.T) {
	g := NewWithT(t)

	database := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Readiness: &v1alpha1.Probe{Command: []string{"pg_isready", "--quiet"}},
	})

	c := container.Of(Mint(database))

	probe := c.ReadinessProbe
	g.Expect(probe.HTTPGet).To(BeNil())
	g.Expect(probe.TCPSocket).To(BeNil())
	g.Expect(probe.Exec).NotTo(BeNil())
	g.Expect(probe.Exec.Command).To(HaveExactElements("pg_isready", "--quiet"))
}

func TestContainerHasNoReadinessProbeWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	c := container.Of(Mint(AComponent))

	g.Expect(c.ReadinessProbe).To(BeNil())
}

func TestContainerHasNoReadinessProbeWhenProbesAreEmpty(t *testing.T) {
	g := NewWithT(t)

	c := container.Of(Mint(AComponent.ThatHas(Probes, &v1alpha1.Probes{})))

	g.Expect(c.ReadinessProbe).To(BeNil())
}

func TestContainerIsAliveWhileItAnswersARequest(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{HTTP: &v1alpha1.HTTPCheck{Path: "/alive", Port: 8080}},
	})

	c := container.Of(Mint(api))

	probe := c.LivenessProbe
	g.Expect(probe).NotTo(BeNil())
	g.Expect(probe.HTTPGet.Path).To(HaveValue(Equal("/alive")))
	g.Expect(probe.HTTPGet.Port.IntValue()).To(Equal(8080))
}

func TestContainerIsFirstCheckedAfterTheInitialDelayOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, InitialDelay: Lasting("1m")},
	})

	c := container.Of(Mint(api))

	g.Expect(c.LivenessProbe.InitialDelaySeconds).To(HaveValue(BeEquivalentTo(60)))
}

func TestContainerIsCheckedAtThePeriodOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Period: Lasting("2m")},
	})

	c := container.Of(Mint(api))

	g.Expect(c.LivenessProbe.PeriodSeconds).To(HaveValue(BeEquivalentTo(120)))
}

func TestCheckFailsAfterTheTimeoutOfTheProbe(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Timeout: Lasting("1m")},
	})

	c := container.Of(Mint(api))

	g.Expect(c.LivenessProbe.TimeoutSeconds).To(HaveValue(BeEquivalentTo(60)))
}

func TestProbeFailsAfterItsNumberOfFailures(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}, Failures: new(int32(5))},
	})

	c := container.Of(Mint(api))

	g.Expect(c.LivenessProbe.FailureThreshold).To(HaveValue(BeEquivalentTo(5)))
}

func TestProbeLeavesItsTimingToKubernetesWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Probes, &v1alpha1.Probes{
		Liveness: &v1alpha1.Probe{TCP: &v1alpha1.TCPCheck{Port: 8080}},
	})

	c := container.Of(Mint(api))

	probe := c.LivenessProbe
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

	c := container.Of(Mint(api))

	requirements := c.Resources
	g.Expect(requirements).NotTo(BeNil())
	g.Expect(requirements.Requests.Cpu().String()).To(Equal("100m"))
}

func TestContainerIsLimitedToTheCPUOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		CPU: &v1alpha1.Allowance{Limit: Amount("2")},
	})

	c := container.Of(Mint(api))

	requirements := c.Resources
	g.Expect(requirements.Limits).NotTo(BeNil())
	g.Expect(requirements.Limits.Cpu().String()).To(Equal("2"))
	g.Expect(requirements.Requests).To(BeNil())
}

func TestContainerRequestsTheMemoryOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		Memory: &v1alpha1.Allowance{Request: Amount("64Mi")},
	})

	c := container.Of(Mint(api))

	requirements := c.Resources
	g.Expect(requirements.Requests).NotTo(BeNil())
	g.Expect(requirements.Requests.Memory().String()).To(Equal("64Mi"))
	g.Expect(requirements.Limits).To(BeNil())
}

func TestContainerIsLimitedToTheMemoryOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Resources, &v1alpha1.Resources{
		Memory: &v1alpha1.Allowance{Limit: Amount("128Mi")},
	})

	c := container.Of(Mint(api))

	requirements := c.Resources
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

	c := container.Of(Mint(api))

	requirements := c.Resources
	g.Expect(requirements.Requests.Cpu().String()).To(Equal("250m"))
	g.Expect(requirements.Requests.Memory().String()).To(Equal("64Mi"))
	g.Expect(requirements.Limits.Cpu().String()).To(Equal("1"))
	g.Expect(requirements.Limits.Memory().String()).To(Equal("128Mi"))
}

func TestContainerHasNoResourcesWhenTheyAreEmpty(t *testing.T) {
	g := NewWithT(t)

	c := container.Of(Mint(AComponent.ThatHas(Resources, &v1alpha1.Resources{})))

	g.Expect(c.Resources).To(BeNil())
}

func TestContainerListensOnThePortsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	api := AComponent.ThatHas(Ports, []v1alpha1.Port{{Port: 8080, Name: "http"}, {Port: 9090}})

	c := container.Of(Mint(api))

	g.Expect(c.Ports).To(HaveExactElements(
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(8080))), HaveField("Name", HaveValue(Equal("http"))), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(9090))), HaveField("Name", BeNil()), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}
