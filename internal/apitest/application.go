package apitest

import (
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/mint"
)

// What a test can say about an application.
var (
	// AppName is the name of the application. Name is the name of a component.
	AppName = mint.NewAttribute[*v1alpha1.Application, string]()
	// Namespace is the namespace of the application.
	Namespace = mint.NewAttribute[*v1alpha1.Application, string]()
	// Components are the components of the application, such as
	// mint.AListOf(AComponent).
	Components = mint.NewAttribute[*v1alpha1.Application, mint.Order[[]v1alpha1.Component]]()
	// Generation is the generation of the application, which counts the
	// changes to its spec.
	Generation = mint.NewAttribute[*v1alpha1.Application, int64]()
	// Conditions are the conditions in the status of the application.
	Conditions = mint.NewAttribute[*v1alpha1.Application, []meta.Condition]()
)

// AnApplication mints an application named shop, with no namespace, no
// components and no status, unless told otherwise.
var AnApplication = mint.A(func(f *mint.Facts[*v1alpha1.Application]) *v1alpha1.Application {
	return &v1alpha1.Application{
		Name:       f.Get(AppName, "shop"),
		Namespace:  f.Get(Namespace, ""),
		Generation: f.Get(Generation, 0),
		Spec:       v1alpha1.ApplicationSpec{Components: f.Mint(Components, mint.AListOf[v1alpha1.Component]())},
		Status:     v1alpha1.ApplicationStatus{Conditions: f.Get(Conditions, nil)},
	}
})
