package k8s

import (
	"fmt"
	"sync"
	"testing"

	pkgTypes "subscriber/pkg/types"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery/fake"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
)

func newAgentOperationsTestSubscriber(t *testing.T) *k8sSubscriber {
	t.Helper()

	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("add core scheme: %v", err)
	}

	discoveryClient := &fake.FakeDiscovery{Fake: &clienttesting.Fake{}}
	discoveryClient.Resources = []*metav1.APIResourceList{
		{
			GroupVersion: "v1",
			APIResources: []metav1.APIResource{
				{Name: "configmaps", Namespaced: true, Kind: "ConfigMap"},
				{Name: "namespaces", Namespaced: false, Kind: "Namespace"},
			},
		},
	}

	return &k8sSubscriber{
		discoveryClient: discoveryClient,
		dynamicClient:   dynamicfake.NewSimpleDynamicClient(scheme),
	}
}

func TestAgentOperationsConcurrent(t *testing.T) {
	subscriber := newAgentOperationsTestSubscriber(t)

	const goroutines = 32
	namespaces := []string{"ns-a", "ns-b", "ns-c", "ns-d"}

	var wg sync.WaitGroup
	errCh := make(chan error, goroutines*2)

	wg.Add(goroutines * 2)
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()

			ns := namespaces[i%len(namespaces)]
			name := fmt.Sprintf("cm-%d", i)
			manifest := fmt.Sprintf(`{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"%s","namespace":"%s"},"data":{"owner":"%s"}}`, name, ns, ns)

			resp, err := subscriber.AgentOperations(pkgTypes.Action{
				RequestType: "create",
				K8SManifest: manifest,
				Namespace:   ns,
				Username:    "race-test",
			})
			if err != nil {
				errCh <- fmt.Errorf("create ConfigMap %s/%s: %w", ns, name, err)
				return
			}
			if resp == nil {
				errCh <- fmt.Errorf("create ConfigMap %s/%s: nil response", ns, name)
				return
			}
			if resp.GetName() != name || resp.GetNamespace() != ns {
				errCh <- fmt.Errorf("create ConfigMap %s/%s: got %s/%s", ns, name, resp.GetNamespace(), resp.GetName())
			}
		}(i)

		go func(i int) {
			defer wg.Done()

			name := fmt.Sprintf("cluster-ns-%d", i)
			manifest := fmt.Sprintf(`{"apiVersion":"v1","kind":"Namespace","metadata":{"name":"%s"}}`, name)

			resp, err := subscriber.AgentOperations(pkgTypes.Action{
				RequestType: "create",
				K8SManifest: manifest,
				Username:    "race-test",
			})
			if err != nil {
				errCh <- fmt.Errorf("create Namespace %s: %w", name, err)
				return
			}
			if resp == nil {
				errCh <- fmt.Errorf("create Namespace %s: nil response", name)
				return
			}
			if resp.GetName() != name {
				errCh <- fmt.Errorf("create Namespace %s: got %s", name, resp.GetName())
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}
