package requests

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"testing"

	"subscriber/pkg/events"
	"subscriber/pkg/graphql"
	"subscriber/pkg/k8s"
	"subscriber/pkg/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type fakeGql struct {
	graphql.SubscriberGql
	mu      sync.Mutex
	payload string
}

func (f *fakeGql) SendRequest(_ string, payload []byte) (string, error) {
	f.mu.Lock()
	f.payload = string(payload)
	f.mu.Unlock()
	return `{"data":{"chaosExperimentRun":"ok"}}`, nil
}

type fakeK8s struct {
	k8s.SubscriberK8s
	err error
}

func (f *fakeK8s) AgentOperations(types.Action) (*unstructured.Unstructured, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &unstructured.Unstructured{}, nil
}

type fakeEvents struct {
	events.SubscriberEvents
	calls []types.WorkflowEvent
	err   error
}

func (f *fakeEvents) SendWorkflowUpdates(_ map[string]string, event types.WorkflowEvent) (string, error) {
	f.calls = append(f.calls, event)
	return "ok", f.err
}

const sampleWorkflowYAML = `apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  name: pod-delete-12345
  namespace: litmus
  labels:
    workflow_id: exp-1
    revision_id: rev-1
    notify_id: notify-1
spec: {}
`

const sampleWorkflowJSON = `{
  "apiVersion": "argoproj.io/v1alpha1",
  "kind": "Workflow",
  "metadata": {
    "name": "pod-delete-json",
    "labels": {
      "workflow_id": "exp-2",
      "revision_id": "rev-2"
    }
  }
}`

func TestRequestProcessor_PropagatesCreateFailure(t *testing.T) {
	k8sErr := errors.New("admission webhook denied the request")
	infraData := map[string]string{"INFRA_ID": "infra-1", "SERVER_ADDR": "http://localhost/query"}

	t.Run("yaml workflow with notify_id and empty requestID", func(t *testing.T) {
		ev := &fakeEvents{}
		req := NewSubscriberRequests(&fakeK8s{err: k8sErr}, nil, ev)
		raw := types.RawData{
			Payload: types.Payload{
				Data: types.Data{
					InfraConnect: types.InfraConnect{
						Action: types.Action{
							RequestType: "create",
							Namespace:   "fallback-ns",
							Username:    "admin",
							K8SManifest: sampleWorkflowYAML,
						},
					},
				},
			},
		}

		err := req.RequestProcessor(infraData, raw)
		require.ErrorContains(t, err, k8sErr.Error())
		require.Len(t, ev.calls, 1)

		got := ev.calls[0]
		assert.Equal(t, "exp-1", got.WorkflowID)
		assert.Equal(t, "rev-1", got.RevisionID)
		require.NotNil(t, got.NotifyID)
		assert.Equal(t, "notify-1", *got.NotifyID)
		assert.Equal(t, "pod-delete-12345", got.Name)
		assert.Equal(t, "litmus", got.Namespace)
		assert.Equal(t, string(types.Error), got.Phase)
		assert.Equal(t, k8sErr.Error(), got.Message)
		assert.NotEmpty(t, got.UID)
		assert.NotEmpty(t, got.FinishedAt)
		assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte("admin")), got.UpdatedBy)
	})

	t.Run("json workflow preserves explicit requestID and action namespace", func(t *testing.T) {
		ev := &fakeEvents{}
		req := NewSubscriberRequests(&fakeK8s{err: k8sErr}, nil, ev)
		raw := types.RawData{
			Payload: types.Payload{
				Data: types.Data{
					InfraConnect: types.InfraConnect{
						Action: types.Action{
							RequestID:   "req-42",
							RequestType: "create",
							Namespace:   "litmus-ns",
							Username:    "alice",
							K8SManifest: sampleWorkflowJSON,
						},
					},
				},
			},
		}

		err := req.RequestProcessor(infraData, raw)
		require.ErrorContains(t, err, k8sErr.Error())
		require.Len(t, ev.calls, 1)

		got := ev.calls[0]
		assert.Equal(t, "req-42", got.UID)
		assert.Equal(t, "litmus-ns", got.Namespace)
		assert.Nil(t, got.NotifyID)
		assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte("alice")), got.UpdatedBy)
	})

	t.Run("report error does not mask original k8s error", func(t *testing.T) {
		ev := &fakeEvents{err: errors.New("graphql unreachable")}
		req := NewSubscriberRequests(&fakeK8s{err: k8sErr}, nil, ev)
		raw := types.RawData{
			Payload: types.Payload{
				Data: types.Data{
					InfraConnect: types.InfraConnect{
						Action: types.Action{
							RequestType: "create",
							K8SManifest: sampleWorkflowYAML,
						},
					},
				},
			},
		}

		err := req.RequestProcessor(infraData, raw)
		require.ErrorContains(t, err, k8sErr.Error())
		assert.Len(t, ev.calls, 1)
	})

	skips := []struct {
		name   string
		action types.Action
		k8sErr error
	}{
		{
			name:   "create succeeds",
			action: types.Action{RequestType: "create", K8SManifest: sampleWorkflowYAML},
		},
		{
			name:   "non-create failure",
			action: types.Action{RequestType: "update", K8SManifest: sampleWorkflowYAML},
			k8sErr: k8sErr,
		},
		{
			name:   "non-workflow manifest",
			action: types.Action{RequestType: "create", K8SManifest: "kind: CronWorkflow\nmetadata:\n  name: c\n  labels:\n    workflow_id: exp-1\n"},
			k8sErr: k8sErr,
		},
		{
			name:   "workflow missing workflow_id label",
			action: types.Action{RequestType: "create", K8SManifest: "kind: Workflow\nmetadata:\n  name: w\n"},
			k8sErr: k8sErr,
		},
		{
			name:   "invalid manifest",
			action: types.Action{RequestType: "create", K8SManifest: ": [invalid"},
			k8sErr: k8sErr,
		},
	}

	for _, tc := range skips {
		t.Run(tc.name, func(t *testing.T) {
			ev := &fakeEvents{}
			req := NewSubscriberRequests(&fakeK8s{err: tc.k8sErr}, nil, ev)
			raw := types.RawData{Payload: types.Payload{Data: types.Data{InfraConnect: types.InfraConnect{Action: tc.action}}}}
			err := req.RequestProcessor(infraData, raw)
			if tc.k8sErr != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Empty(t, ev.calls)
		})
	}
}

func TestRequestProcessor_CreateFailureGraphQLPayload(t *testing.T) {
	k8sErr := errors.New(`forbidden: pod "x" is denied`)
	gql := &fakeGql{}
	ev := events.NewSubscriberEventsOperator(gql, nil)
	req := NewSubscriberRequests(&fakeK8s{err: k8sErr}, nil, ev)
	infraData := map[string]string{
		"INFRA_ID":    "infra-1",
		"ACCESS_KEY":  "key-1",
		"VERSION":     "3.0.0",
		"SERVER_ADDR": "http://localhost/query",
	}
	raw := types.RawData{
		Payload: types.Payload{
			Data: types.Data{
				InfraConnect: types.InfraConnect{
					Action: types.Action{
						RequestType: "create",
						Username:    "admin",
						K8SManifest: sampleWorkflowYAML,
					},
				},
			},
		},
	}

	err := req.RequestProcessor(infraData, raw)
	require.ErrorContains(t, err, k8sErr.Error())
	require.NotEmpty(t, gql.payload)

	var body struct {
		Query string `json:"query"`
	}
	require.NoError(t, json.Unmarshal([]byte(gql.payload), &body))
	assert.Contains(t, body.Query, `experimentID: "exp-1"`)
	assert.Contains(t, body.Query, `revisionID:"rev-1"`)
	assert.Contains(t, body.Query, `notifyID:"notify-1"`)
	assert.Contains(t, body.Query, `completed: true`)
	assert.Contains(t, body.Query, `updatedBy:"`+base64.RawURLEncoding.EncodeToString([]byte("admin"))+`"`)

	m := regexp.MustCompile(`executionData:"([^"]+)"`).FindStringSubmatch(body.Query)
	require.Len(t, m, 2)
	decoded, err := base64.StdEncoding.DecodeString(m[1])
	require.NoError(t, err)
	var wfEvent types.WorkflowEvent
	require.NoError(t, json.Unmarshal(decoded, &wfEvent))
	assert.Equal(t, string(types.Error), wfEvent.Phase)
	assert.Equal(t, k8sErr.Error(), wfEvent.Message)
	assert.NotEmpty(t, wfEvent.FinishedAt)
	assert.NotEmpty(t, wfEvent.UID)
}

func TestRequestProcessor_ConcurrentCreateFailureAndWorkflowUpdates(t *testing.T) {
	k8sErr := errors.New("admission webhook denied")
	gql := &fakeGql{}
	ev := events.NewSubscriberEventsOperator(gql, nil)
	req := NewSubscriberRequests(&fakeK8s{err: k8sErr}, nil, ev)
	infraData := map[string]string{
		"INFRA_ID":    "infra-1",
		"ACCESS_KEY":  "key-1",
		"VERSION":     "3.0.0",
		"SERVER_ADDR": "http://localhost/query",
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			raw := types.RawData{
				Payload: types.Payload{
					Data: types.Data{
						InfraConnect: types.InfraConnect{
							Action: types.Action{
								RequestID:   fmt.Sprintf("req-%d", n),
								RequestType: "create",
								K8SManifest: sampleWorkflowYAML,
							},
						},
					},
				},
			}
			_ = req.RequestProcessor(infraData, raw)
		}(i)
		go func(n int) {
			defer wg.Done()
			_, _ = ev.SendWorkflowUpdates(infraData, types.WorkflowEvent{
				UID:        fmt.Sprintf("wf-%d", n),
				WorkflowID: "exp-1",
				Phase:      "Running",
				Nodes:      map[string]types.Node{},
			})
		}(i)
	}
	wg.Wait()
}
