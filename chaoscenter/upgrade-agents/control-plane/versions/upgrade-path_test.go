package versions

import (
	"testing"

	log "github.com/sirupsen/logrus"
)

// A rollback to an earlier ChaosCenter release leaves the stored version ahead of
// the target version, and the agent has no downgrade path to walk.
func TestRunRejectsDowngrade(t *testing.T) {
	m := &UpgradeManager{
		Logger:          log.New(),
		PreviousVersion: ParseVersion("3.33.0"),
		TargetVersion:   ParseVersion("3.32.0"),
	}

	if err := m.Run(); err == nil {
		t.Fatal("Run() accepted a downgrade from 3.33.0 to 3.32.0")
	}
}

// Two version strings that differ can still parse to the same Version, which
// leaves the upgrade path empty.
func TestRunRejectsEmptyUpgradePath(t *testing.T) {
	m := &UpgradeManager{
		Logger:          log.New(),
		PreviousVersion: ParseVersion("3.9"),
		TargetVersion:   ParseVersion("3.9.0"),
	}

	if err := m.Run(); err == nil {
		t.Fatal("Run() accepted an upgrade with an empty upgrade path")
	}
}
