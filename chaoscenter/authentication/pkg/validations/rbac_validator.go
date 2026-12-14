package validations

import (
	"errors"

	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/services"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
)

func ValidateProjectAccess(uid string, projectID string, requiredRoles []string, invitation string, service services.ApplicationService) (*entities.Project, error) {
	user, err := service.GetUser(uid)
	if err != nil {
		log.Errorf("authgRPC Error: querying for user -  %s", err)
		return nil, err
	}
	if user.DeactivatedAt != nil {
		log.Error("authgRPC Error: Deactivated User")
		return nil, errors.New("auth gRPC - Deactivated User")
	}

	// Check for project permission validity
	filter := bson.D{
		{Key: "_id", Value: projectID},
		{Key: "members", Value: bson.D{
			{Key: "$elemMatch", Value: bson.D{
				{Key: "user_id", Value: uid},
				{Key: "role", Value: bson.D{
					{Key: "$in", Value: requiredRoles},
				}},
				{Key: "invitation", Value: invitation},
			}},
		}},
	}

	// Check for permission over projects
	projects, err := service.GetProjects(filter)
	if err != nil {
		log.Errorf("authgRPC Error: %s", err)
		return nil, err
	}
	if len(projects) == 0 {
		return nil, errors.New("auth gRPC - Unauthorized")
	}

	return projects[0], nil
}

func RbacValidator(uid string, projectID string, requiredRoles []string, invitation string, service services.ApplicationService) error {
	_, err := ValidateProjectAccess(uid, projectID, requiredRoles, invitation, service)
	return err
}
