package apitest

import (
	"time"

	"k8s.io/apimachinery/pkg/api/resource"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// Amount returns a quantity of the API, written as in an Application: 500m,
// 64Mi. It panics on a quantity it can't read.
func Amount(text string) *v1alpha1.Quantity {
	return &v1alpha1.Quantity{Quantity: resource.MustParse(text)}
}

// Lasting returns a duration of the API, written as in an Application: 30s,
// 1m. It panics on a duration it can't read.
func Lasting(text string) *v1alpha1.Duration {
	d, err := time.ParseDuration(text)
	if err != nil {
		panic(err)
	}
	return &v1alpha1.Duration{Duration: meta.Duration{Duration: d}}
}
