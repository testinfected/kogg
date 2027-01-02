//go:build acceptance

// Package service holds the acceptance steps on the Services Kogg
// creates.
package service

import (
	"context"
	"strconv"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// services are the columns of a table of Services.
var services = harness.Projection[core.Service]{
	"name":    func(s core.Service) string { return s.Name },
	"type":    func(s core.Service) string { return string(s.Spec.Type) },
	"address": address,
}

// ports are the columns of a table of the ports of a Service.
var ports = harness.Projection[core.ServicePort]{
	"name":        func(p core.ServicePort) string { return p.Name },
	"port":        func(p core.ServicePort) string { return strconv.Itoa(int(p.Port)) },
	"target port": func(p core.ServicePort) string { return p.TargetPort.String() },
	"protocol":    func(p core.ServicePort) string { return string(p.Protocol) },
}

// Steps are the steps on Services.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the Services are:$`, s.expectServices)
	sc.Step(`^the Service "([^"]*)" exposes the ports:$`, s.expectPorts)
	sc.Step(`^there are no Services$`, s.expectNoServices)
}

// expectServices checks that the Services of the scenario's namespace are
// those of the table, on the columns it has.
func (s Steps) expectServices(ctx context.Context, table *godog.Table) error {
	expectations, err := harness.NewExpectations("Services", table, services)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		g.Expect(expectations.Of(s.list(ctx, g))).To(ConsistOf(expectations.Expected()))
	})
}

// expectPorts checks that a Service exposes exactly the ports of the table.
func (s Steps) expectPorts(ctx context.Context, name string, table *godog.Table) error {
	expectations, err := harness.NewExpectations("ports", table, ports)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var service core.Service
		g.Expect(s.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &service)).To(Succeed())
		g.Expect(expectations.Of(service.Spec.Ports)).To(ConsistOf(expectations.Expected()))
	})
}

// expectNoServices checks that the scenario's namespace has no Service, once
// those Kogg removes are gone, and that it stays so.
func (s Steps) expectNoServices(ctx context.Context) error {
	return harness.Settles(func(g Gomega) {
		names := []string{}
		for _, service := range s.list(ctx, g) {
			names = append(names, service.Name)
		}
		g.Expect(names).To(BeEmpty(), "names of the Services")
	})
}

// address returns the address of a Service inside the cluster, or "none" for
// one without an address of its own, whose name resolves to its pods.
func address(s core.Service) string {
	if s.Spec.ClusterIP == core.ClusterIPNone {
		return "none"
	}
	return s.Spec.ClusterIP
}

func (s Steps) list(ctx context.Context, g Gomega) []core.Service {
	var list core.ServiceList
	g.Expect(s.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
	return list.Items
}
