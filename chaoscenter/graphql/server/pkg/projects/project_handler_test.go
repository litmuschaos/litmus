package projects

import (
	"context"
	"errors"
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb"
	dbMocks "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/mocks"
	dbSchemaProject "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestProjectInitializer_Success(t *testing.T) {
	mockOp := new(dbMocks.MongoOperator)

	mockOp.On("Create", mock.Anything, mongodb.ImageRegistryCollection, mock.Anything).
		Return(nil).Once()

	proj := dbSchemaProject.Project{
		ID: "test-project-id",
		Audit: mongodb.Audit{
			CreatedBy: mongodb.UserDetailResponse{Username: "test-user"},
			UpdatedBy: mongodb.UserDetailResponse{Username: "test-user"},
		},
	}

	err := ProjectInitializer(context.Background(), proj, "admin", mockOp)

	assert.NoError(t, err)
	mockOp.AssertExpectations(t)
}

func TestProjectInitializer_DBError(t *testing.T) {
	mockOp := new(dbMocks.MongoOperator)

	dbErr := errors.New("failed to insert image registry")
	mockOp.On("Create", mock.Anything, mongodb.ImageRegistryCollection, mock.Anything).
		Return(dbErr).Once()

	proj := dbSchemaProject.Project{
		ID: "test-project-id",
		Audit: mongodb.Audit{
			CreatedBy: mongodb.UserDetailResponse{Username: "test-user"},
			UpdatedBy: mongodb.UserDetailResponse{Username: "test-user"},
		},
	}

	err := ProjectInitializer(context.Background(), proj, "admin", mockOp)

	assert.Error(t, err)
	assert.Equal(t, dbErr, err)
	mockOp.AssertExpectations(t)
}

func TestProjectCleanup_RemovesEnvironments(t *testing.T) {
	mockOp := new(dbMocks.MongoOperator)

	mockOp.On("UpdateMany", mock.Anything, mongodb.EnvironmentCollection,
		mock.MatchedBy(func(query bson.D) bool {
			m := query.Map()
			return m["project_id"] == "test-project-id" && m["is_removed"] == false
		}),
		mock.MatchedBy(func(update bson.D) bool {
			set, ok := update.Map()["$set"].(bson.D)
			return ok && set.Map()["is_removed"] == true
		}),
		mock.Anything,
	).Return(&mongo.UpdateResult{ModifiedCount: 2}, nil).Once()

	err := ProjectCleanup(context.Background(), "test-project-id", mockOp)

	assert.NoError(t, err)
	mockOp.AssertExpectations(t)
}

func TestProjectCleanup_DBError(t *testing.T) {
	mockOp := new(dbMocks.MongoOperator)

	dbErr := errors.New("failed to update environments")
	mockOp.On("UpdateMany", mock.Anything, mongodb.EnvironmentCollection, mock.Anything, mock.Anything, mock.Anything).
		Return((*mongo.UpdateResult)(nil), dbErr).Once()

	err := ProjectCleanup(context.Background(), "test-project-id", mockOp)

	assert.Equal(t, dbErr, err)
	mockOp.AssertExpectations(t)
}

func TestProjectCleanup_EmptyID(t *testing.T) {
	mongodbMockOperator := new(dbMocks.MongoOperator)
	err := ProjectCleanup(context.Background(), "", mongodbMockOperator)
	assert.Error(t, err)
	mongodbMockOperator.AssertNotCalled(t, "UpdateMany", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestProjectCreationEvent_DecodesDeleteKey(t *testing.T) {
	raw, err := bson.Marshal(bson.M{"operationType": "delete", "documentKey": bson.M{"_id": "p1"}})
	assert.NoError(t, err)
	var event dbSchemaProject.ProjectCreationEvent
	assert.NoError(t, bson.Unmarshal(raw, &event))
	assert.Equal(t, "delete", event.OperationType)
	assert.Equal(t, "p1", event.DocumentKey.ID)
	assert.Empty(t, event.FullDocument.ID)
}
