package stateless

import (
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// env returns the environment variables of the container, in their order.
func env(vars []v1alpha1.EnvVar) []*core.EnvVarApplyConfiguration {
	env := make([]*core.EnvVarApplyConfiguration, 0, len(vars))
	for _, v := range vars {
		env = append(env, envVar(v))
	}
	return env
}

// envVar returns variable v of the container, with its value or where
// Kubernetes takes it from.
func envVar(v v1alpha1.EnvVar) *core.EnvVarApplyConfiguration {
	if v.From != nil {
		return core.EnvVar().WithName(v.Name).WithValueFrom(valueFrom(*v.From))
	}
	return core.EnvVar().WithName(v.Name).WithValue(value(v))
}

// value returns the value of variable v, which the schema requires when it
// has no source.
func value(v v1alpha1.EnvVar) string {
	return *v.Value
}

// valueFrom returns the reference to the key that holds the value of a
// variable.
func valueFrom(source v1alpha1.ValueSource) *core.EnvVarSourceApplyConfiguration {
	if source.ConfigMap != "" {
		return core.EnvVarSource().
			WithConfigMapKeyRef(core.ConfigMapKeySelector().WithName(source.ConfigMap).WithKey(source.Key))
	}
	return core.EnvVarSource().
		WithSecretKeyRef(core.SecretKeySelector().WithName(source.Secret).WithKey(source.Key))
}
