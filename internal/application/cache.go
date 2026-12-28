package application

import (
	"fmt"

	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// CacheOptions returns what the cache of the manager holds: only the pods of
// components, which Kogg labels, rather than every pod of the cluster
// (ADR-0020). The cache keeps every other kind whole.
func CacheOptions() cache.Options {
	return cache.Options{
		ByObject: map[client.Object]cache.ByObject{
			&core.Pod{}: {
				Label: componentSelector(),
			},
		},
	}
}

// componentSelector selects the pods of components: those labelled
// kogg.io/component, whatever its value. The label is a constant, so failing
// to make it into a selector is a mistake in the code, not in the cluster:
// it panics.
func componentSelector() labels.Selector {
	isComponent, err := labels.NewRequirement(v1alpha1.ComponentLabel, selection.Exists, nil)
	if err != nil {
		panic(fmt.Errorf("cannot make %s into a selector: %w", v1alpha1.ComponentLabel, err))
	}
	return labels.NewSelector().Add(*isComponent)
}
