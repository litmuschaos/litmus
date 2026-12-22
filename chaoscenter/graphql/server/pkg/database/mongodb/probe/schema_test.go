package probe

import (
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
	"github.com/stretchr/testify/assert"
)

func TestGetOutputProbeKeepsPostRequestFields(t *testing.T) {
	contentType, body, bodyPath := "application/json", `{"a":1}`, "/tmp/body.json"
	p := &Probe{
		Type:               "httpProbe",
		InfrastructureType: model.InfrastructureTypeKubernetes,
		KubernetesHTTPProperties: &KubernetesHTTPProbe{
			Method: Method{POST: &POST{
				Criteria:     "==",
				ResponseCode: "201",
				ContentType:  &contentType,
				Body:         &body,
				BodyPath:     &bodyPath,
			}},
		},
	}

	post := p.GetOutputProbe().KubernetesHTTPProperties.Method.Post

	assert.Equal(t, &contentType, post.ContentType)
	assert.Equal(t, &body, post.Body)
	assert.Equal(t, &bodyPath, post.BodyPath)
}
