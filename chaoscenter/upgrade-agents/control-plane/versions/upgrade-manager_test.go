package versions

import (
	"context"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// unreachableClient returns a client pointed at a closed port, so every write
// fails without needing a running database.
func unreachableClient(t *testing.T) *mongo.Client {
	t.Helper()

	opts := options.Client().
		ApplyURI("mongodb://127.0.0.1:1").
		SetServerSelectionTimeout(200 * time.Millisecond)

	client, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		t.Fatalf("could not build the mongo client: %v", err)
	}
	return client
}

// Run must not report success when the version write fails: the stored version
// would stay behind and the next start would replay the whole upgrade path.
func TestRunReturnsVersionWriteError(t *testing.T) {
	m := &UpgradeManager{
		Logger:          log.New(),
		DBClient:        unreachableClient(t),
		PreviousVersion: ParseVersion("3.14.0"),
		TargetVersion:   ParseVersion("3.15.0"),
	}

	if err := m.Run(); err == nil {
		t.Fatal("Run() returned nil even though the version write failed")
	}
}
