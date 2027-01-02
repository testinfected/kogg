package service_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/service"
)

func TestPortsHaveTheNameOfThoseOfTheComponentWhenGiven(t *testing.T) {
	g := NewWithT(t)

	ports := service.Ports([]v1alpha1.Port{{Port: 8080, Name: "http"}, {Port: 9090}})

	g.Expect(ports).To(HaveExactElements(
		HaveField("Name", HaveValue(Equal("http"))),
		HaveField("Name", BeNil()),
	))
}
