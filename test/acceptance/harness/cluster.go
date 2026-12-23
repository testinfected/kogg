//go:build acceptance

package harness

import (
	"fmt"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
)

// Cluster is the acceptance cluster, seen as a user sees it: Applications
// are read and written as plain YAML, without Kogg's Go types.
type Cluster struct {
	// Client reads and writes the built-in Kubernetes types.
	Client client.Client
	// Dynamic reads and writes any resource as plain YAML.
	Dynamic dynamic.Interface
	// Clientset reads events and logs.
	Clientset kubernetes.Interface
}

// Connect connects to the cluster of a kubeconfig file.
func Connect(kubeconfig string) (*Cluster, error) {
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to read kubeconfig %s: %w", kubeconfig, err)
	}
	// By default the client holds requests back beyond a few per second.
	// Scenarios running at once would then look at the cluster less often
	// than their checks say
	cfg.QPS = -1
	httpClient, err := rest.HTTPClientFor(cfg)
	if err != nil {
		return nil, err
	}
	mapper, err := apiutil.NewDynamicRESTMapper(cfg, httpClient)
	if err != nil {
		return nil, err
	}
	c, err := client.New(cfg, client.Options{Mapper: mapper})
	if err != nil {
		return nil, err
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &Cluster{Client: c, Dynamic: dyn, Clientset: clientset}, nil
}
