package controllers

import (
	"encoding/json"
	"testing"
)

func TestAPIResponse_GitOpsDisabled(t *testing.T) {
	var res apiResponse
	if err := json.Unmarshal([]byte(`{"data":{"gitopsNotifier":"GitOps Disabled"}}`), &res); err != nil {
		t.Fatal(err)
	}
	if res.Data.GitopsNotifier != gitOpsDisabledResponse {
		t.Errorf("GitopsNotifier = %q, want %q", res.Data.GitopsNotifier, gitOpsDisabledResponse)
	}
}
