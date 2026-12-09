package events

import (
	"errors"
	"testing"

	"subscriber/pkg/k8s"

	"github.com/stretchr/testify/assert"
	"k8s.io/client-go/rest"
)

// fakeSubscriberK8s overrides only the method under test; other interface
// methods are unused and panic via the embedded nil interface if ever called.
type fakeSubscriberK8s struct {
	k8s.SubscriberK8s
	kubeConfig func() (*rest.Config, error)
}

func (f fakeSubscriberK8s) GetKubeConfig() (*rest.Config, error) {
	return f.kubeConfig()
}

// StopWorkflow must not panic when the kube config cannot be obtained
// (e.g. transient API-server failures); it should return the error instead.
func TestStopWorkflowKubeConfigError(t *testing.T) {
	ev := NewSubscriberEventsOperator(nil, fakeSubscriberK8s{
		kubeConfig: func() (*rest.Config, error) {
			return nil, errors.New("kubeconfig unavailable")
		},
	})

	err := ev.StopWorkflow("wf-name", "default")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error in getting kube config")
}
