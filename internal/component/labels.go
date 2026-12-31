package component

import "github.com/testinfected/kogg/api/v1alpha1"

// Selector returns the labels that select the pods of the component named
// component of the Application named application. They never change, as
// Kubernetes refuses a new selector on a resource that exists.
func Selector(application, component string) map[string]string {
	return map[string]string{
		v1alpha1.ApplicationLabel: application,
		v1alpha1.ComponentLabel:   component,
	}
}

// Labels returns the labels of the resources and the pods of the component
// named component of the Application named application: those of its
// Selector, and those that tools read.
func Labels(application, component string) map[string]string {
	labels := Selector(application, component)
	labels[v1alpha1.ManagedByLabel] = v1alpha1.Manager
	labels[v1alpha1.PartOfLabel] = application
	return labels
}
