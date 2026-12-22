package utils

import (
	"testing"

	"github.com/litmuschaos/chaos-operator/api/litmuschaos/v1alpha1"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
	dbSchemaProbe "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/probe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestK8SProbeKeepsInitialDelay(t *testing.T) {
	delay := "30s"

	probe := AddK8SProbeProperties(&dbSchemaProbe.Probe{}, model.ProbeRequest{
		K8sProperties: &model.K8SProbeRequest{InitialDelay: &delay},
	})
	assert.Equal(t, &delay, probe.K8SProperties.InitialDelay)

	request, err := ProbeInputsToProbeRequestConverter(v1alpha1.ProbeAttributes{
		Name:           "p",
		Type:           "k8sProbe",
		K8sProbeInputs: &v1alpha1.K8sProbeInputs{Version: "v1", Resource: "pods", Operation: "present"},
		RunProperties:  v1alpha1.RunProperty{ProbeTimeout: "5s", Interval: "2s", InitialDelay: delay},
	})
	require.NoError(t, err)
	require.NotNil(t, request.K8sProperties.InitialDelay)
	assert.Equal(t, delay, *request.K8sProperties.InitialDelay)
}
