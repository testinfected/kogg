package stateless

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

// probe returns probe p of the container, with the check it makes.
func probe(p v1alpha1.Probe) *core.ProbeApplyConfiguration {
	probe := core.Probe()
	if p.HTTP != nil {
		probe.WithHTTPGet(httpGet(*p.HTTP))
	}
	if p.TCP != nil {
		probe.WithTCPSocket(tcpSocket(*p.TCP))
	}
	if len(p.Command) > 0 {
		probe.WithExec(core.ExecAction().WithCommand(p.Command...))
	}
	return probe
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
