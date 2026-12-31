package container

import (
	"k8s.io/apimachinery/pkg/util/intstr"
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// readinessProbe returns the readiness probe of the container, or nil when
// the component has none.
func readinessProbe(probes *v1alpha1.Probes) *core.ProbeApplyConfiguration {
	if probes == nil || probes.Readiness == nil {
		return nil
	}
	return probe(*probes.Readiness)
}

// livenessProbe returns the liveness probe of the container, or nil when the
// component has none.
func livenessProbe(probes *v1alpha1.Probes) *core.ProbeApplyConfiguration {
	if probes == nil || probes.Liveness == nil {
		return nil
	}
	return probe(*probes.Liveness)
}

// probe returns probe p of the container, with the check it makes and its
// timing.
func probe(p v1alpha1.Probe) *core.ProbeApplyConfiguration {
	probe := core.Probe()
	setCheck(probe, p)
	setTiming(probe, p)
	return probe
}

// setCheck gives probe the check that p makes.
func setCheck(probe *core.ProbeApplyConfiguration, p v1alpha1.Probe) {
	if p.HTTP != nil {
		probe.WithHTTPGet(httpGet(*p.HTTP))
	}
	if p.TCP != nil {
		probe.WithTCPSocket(tcpSocket(*p.TCP))
	}
	if len(p.Command) > 0 {
		probe.WithExec(core.ExecAction().WithCommand(p.Command...))
	}
}

// setTiming gives probe the timing of p. It leaves out what p doesn't give,
// for Kubernetes to choose.
func setTiming(probe *core.ProbeApplyConfiguration, p v1alpha1.Probe) {
	if p.InitialDelay != nil {
		probe.WithInitialDelaySeconds(seconds(*p.InitialDelay))
	}
	if p.Period != nil {
		probe.WithPeriodSeconds(seconds(*p.Period))
	}
	if p.Timeout != nil {
		probe.WithTimeoutSeconds(seconds(*p.Timeout))
	}
	if p.Failures != nil {
		probe.WithFailureThreshold(*p.Failures)
	}
}

// seconds returns d in seconds, as Kubernetes takes it. Nothing is lost: the
// API only accepts whole seconds, at most 24 hours.
func seconds(d v1alpha1.Duration) int32 {
	return int32(d.Seconds())
}

// httpGet returns the request that makes an HTTP check.
func httpGet(check v1alpha1.HTTPCheck) *core.HTTPGetActionApplyConfiguration {
	return core.HTTPGetAction().
		WithPath(check.Path).
		WithPort(intstr.FromInt32(check.Port))
}

// tcpSocket returns the connection that makes a TCP check.
func tcpSocket(check v1alpha1.TCPCheck) *core.TCPSocketActionApplyConfiguration {
	return core.TCPSocketAction().WithPort(intstr.FromInt32(check.Port))
}
