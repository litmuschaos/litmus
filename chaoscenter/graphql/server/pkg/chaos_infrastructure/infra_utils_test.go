package chaos_infrastructure_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v4"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/chaos_infrastructure"
	store "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/data-store"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb"
	dbChaosInfra "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/chaos_infrastructure"
	dbMocks "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func TestManifestParser_CustomTLSCert(t *testing.T) {
	testCertValue := "dGVzdC1jdXN0b20tdGxzLWNlcnQtZml4dHVyZQ=="

	testCases := []struct {
		name     string
		rootPath string
		scope    string
	}{
		{
			name:     "cluster scope manifest",
			rootPath: "../../manifests/cluster",
			scope:    "cluster",
		},
		{
			name:     "namespace scope manifest",
			rootPath: "../../manifests/namespace",
			scope:    "namespace",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			infra := dbChaosInfra.ChaosInfra{
				InfraID:    "test-infra-id",
				AccessKey:  "test-access-key",
				InfraScope: tc.scope,
			}
			config := &chaos_infrastructure.SubscriberConfigurations{
				ServerEndpoint: "https://chaoscenter.litmus.io/query",
				TLSCert:        testCertValue,
			}

			manifestBytes, err := chaos_infrastructure.ManifestParser(infra, tc.rootPath, config)
			require.NoError(t, err, "ManifestParser should succeed for %s", tc.name)
			require.NotEmpty(t, manifestBytes)

			var (
				foundConfigMap bool
				foundSecret    bool
			)

			decoder := yaml.NewDecoder(bytes.NewReader(manifestBytes))
			for {
				var doc map[string]interface{}
				decodeErr := decoder.Decode(&doc)
				if decodeErr == io.EOF {
					break
				}
				require.NoError(t, decodeErr, "Failed to decode YAML document")

				kind, _ := doc["kind"].(string)
				metadata, _ := doc["metadata"].(map[interface{}]interface{})
				name, _ := metadata["name"].(string)

				if kind == "ConfigMap" && name == "subscriber-config" {
					foundConfigMap = true
					data, ok := doc["data"].(map[interface{}]interface{})
					require.True(t, ok, "subscriber-config must have data block")

					// CUSTOM_TLS_CERT must NOT be present in subscriber-config ConfigMap
					_, hasCert := data["CUSTOM_TLS_CERT"]
					assert.False(t, hasCert, "CUSTOM_TLS_CERT must not be present in subscriber-config ConfigMap data")
				}

				if kind == "Secret" && name == "subscriber-secret" {
					foundSecret = true
					stringData, ok := doc["stringData"].(map[interface{}]interface{})
					require.True(t, ok, "subscriber-secret must have stringData block")

					// CUSTOM_TLS_CERT must be present in subscriber-secret with substituted fixture value
					certVal, hasCert := stringData["CUSTOM_TLS_CERT"]
					assert.True(t, hasCert, "CUSTOM_TLS_CERT must be present in subscriber-secret stringData")
					assert.Equal(t, testCertValue, certVal, "CUSTOM_TLS_CERT value must match substituted test cert fixture")
				}
			}

			assert.True(t, foundConfigMap, "subscriber-config ConfigMap was not found in parsed manifests")
			assert.True(t, foundSecret, "subscriber-secret Secret was not found in parsed manifests")
		})
	}
}

func TestManifestParser_NodeSelector(t *testing.T) {
	baseConfig := &chaos_infrastructure.SubscriberConfigurations{
		ServerEndpoint: "https://chaoscenter.litmus.io/query",
	}

	t.Run("empty nodeSelector string does not panic", func(t *testing.T) {
		empty := ""
		infra := dbChaosInfra.ChaosInfra{
			InfraID:      "test-infra-id",
			AccessKey:    "test-access-key",
			InfraScope:   "cluster",
			NodeSelector: &empty,
		}

		manifestBytes, err := chaos_infrastructure.ManifestParser(infra, "../../manifests/cluster", baseConfig)
		require.NoError(t, err)
		assert.NotContains(t, string(manifestBytes), "#{NODE_SELECTOR}")
	})

	t.Run("valid nodeSelector with trailing comma and equals in value", func(t *testing.T) {
		ns := "disk=ssd, expr=a=b,"
		infra := dbChaosInfra.ChaosInfra{
			InfraID:      "test-infra-id",
			AccessKey:    "test-access-key",
			InfraScope:   "cluster",
			NodeSelector: &ns,
		}

		manifestBytes, err := chaos_infrastructure.ManifestParser(infra, "../../manifests/cluster", baseConfig)
		require.NoError(t, err)
		out := string(manifestBytes)
		assert.Contains(t, out, "disk: ssd")
		assert.Contains(t, out, "expr: a=b")
	})

	t.Run("malformed nodeSelector without equals returns error instead of panicking", func(t *testing.T) {
		bad := "invalid-entry"
		infra := dbChaosInfra.ChaosInfra{
			InfraID:      "test-infra-id",
			AccessKey:    "test-access-key",
			InfraScope:   "cluster",
			NodeSelector: &bad,
		}

		_, err := chaos_infrastructure.ManifestParser(infra, "../../manifests/cluster", baseConfig)
		require.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "invalid nodeSelector entry"))
	})

	t.Run("nodeSelector with empty key returns error", func(t *testing.T) {
		bad := "=value"
		infra := dbChaosInfra.ChaosInfra{
			InfraID:      "test-infra-id",
			AccessKey:    "test-access-key",
			InfraScope:   "cluster",
			NodeSelector: &bad,
		}

		_, err := chaos_infrastructure.ManifestParser(infra, "../../manifests/cluster", baseConfig)
		require.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "invalid nodeSelector entry"))
	})
}

func TestGetK8sInfraYaml_InvalidScope(t *testing.T) {
	infra := dbChaosInfra.ChaosInfra{
		InfraID:    "test-infra-id",
		InfraScope: "",
	}

	_, err := chaos_infrastructure.GetK8sInfraYaml("https://chaoscenter.litmus.io", infra)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid infra scope")
}

func TestSendExperimentToSubscriber_Guards(t *testing.T) {
	t.Run("nil store and nil workflow do not panic", func(t *testing.T) {
		assert.NotPanics(t, func() {
			chaos_infrastructure.SendExperimentToSubscriber("proj-1", nil, nil, nil, "create", nil)
			chaos_infrastructure.SendExperimentToSubscriber("proj-1", &model.ChaosExperimentRequest{}, nil, nil, "create", nil)
			chaos_infrastructure.SendRequestToSubscriber(chaos_infrastructure.SubscriberRequests{InfraID: "infra-1"}, store.StateData{})
		})
	})

	t.Run("valid store delivers action to connected infra channel", func(t *testing.T) {
		s := store.NewStore()
		ch := make(chan *model.InfraActionResponse, 1)
		s.ConnectedInfra["infra-1"] = ch

		chaos_infrastructure.SendExperimentToSubscriber("proj-1", &model.ChaosExperimentRequest{
			InfraID:            "infra-1",
			ExperimentManifest: "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  namespace: litmus\n",
		}, nil, nil, "create", s)

		select {
		case msg := <-ch:
			assert.Equal(t, "proj-1", msg.ProjectID)
			assert.Equal(t, "create", msg.Action.RequestType)
			assert.Equal(t, "litmus", msg.Action.Namespace)
		default:
			t.Fatal("expected action to be sent to connected infra channel")
		}
	})
}

func TestInfraValidateJWT_ClaimGuards(t *testing.T) {
	origOperator := mongodb.Operator
	t.Cleanup(func() {
		mongodb.Operator = origOperator
	})

	mockOp := new(dbMocks.MongoOperator)
	mockOp.On("GetAuthConfig", mock.Anything, "salt").Return(&mongodb.AuthConfig{
		Key:   "salt",
		Value: "test-secret-salt",
	}, nil)
	mongodb.Operator = mockOp

	signToken := func(claims jwt.MapClaims) string {
		tkn := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := tkn.SignedString([]byte("test-secret-salt"))
		require.NoError(t, err)
		return signed
	}

	t.Run("valid token returns chaos_infra_id", func(t *testing.T) {
		token := signToken(jwt.MapClaims{"chaos_infra_id": "infra-123"})
		got, err := chaos_infrastructure.InfraValidateJWT(token)
		require.NoError(t, err)
		assert.Equal(t, "infra-123", got)
	})

	t.Run("missing chaos_infra_id claim returns error instead of panicking", func(t *testing.T) {
		token := signToken(jwt.MapClaims{"username": "alice"})
		_, err := chaos_infrastructure.InfraValidateJWT(token)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid chaos_infra_id claim")
	})

	t.Run("non-string chaos_infra_id claim returns error instead of panicking", func(t *testing.T) {
		token := signToken(jwt.MapClaims{"chaos_infra_id": 12345})
		_, err := chaos_infrastructure.InfraValidateJWT(token)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid chaos_infra_id claim")
	})

	t.Run("empty chaos_infra_id claim returns error", func(t *testing.T) {
		token := signToken(jwt.MapClaims{"chaos_infra_id": ""})
		_, err := chaos_infrastructure.InfraValidateJWT(token)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid chaos_infra_id claim")
	})
}
