package chaoshub

import (
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/utils"
)

func TestIsDefaultHubEnabled(t *testing.T) {
	orig := utils.Config.DisableDefaultChaosHub
	defer func() { utils.Config.DisableDefaultChaosHub = orig }()

	utils.Config.DisableDefaultChaosHub = false
	if !isDefaultHubEnabled() {
		t.Error("expected default hub to be enabled when DisableDefaultChaosHub is false")
	}

	utils.Config.DisableDefaultChaosHub = true
	if isDefaultHubEnabled() {
		t.Error("expected default hub to be disabled when DisableDefaultChaosHub is true")
	}
}
