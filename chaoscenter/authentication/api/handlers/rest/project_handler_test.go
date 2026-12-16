package rest_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/handlers/rest"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/mocks"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/services"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/utils"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/validations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestGetUserWithProject(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Failed to retrieve user with projects", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		username := "testUser"
		w := httptest.NewRecorder()
		c := GetTestGinContext(w)
		c.Params = gin.Params{
			{"username", username},
		}
		c.Set("username", username)
		c.Set("role", string(entities.RoleUser))

		user := &entities.User{
			ID:       "testUID",
			Username: "testUser",
			Email:    "test@example.com",
		}
		response := &entities.ListProjectResponse{}

		request := &entities.ListProjectRequest{
			UserID: "testUID",
		}

		service.On("FindUserByUsername", "testUser").Return(user, errors.New("failed"))
		service.On("GetProjectsByUserID", request).Return(response, errors.New("failed"))

		rest.GetUserWithProject(service)(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Successfully retrieve user with projects", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		username := "testUser1"
		f := httptest.NewRecorder()
		c := GetTestGinContext(f)
		c.Params = gin.Params{
			{"username", username},
		}
		c.Set("username", username)
		c.Set("role", string(entities.RoleUser))

		user := &entities.User{
			ID:       "testUID",
			Username: "testUser1",
			Email:    "test@example.com",
		}

		response := &entities.ListProjectResponse{}

		fieldName := entities.ProjectSortingFieldTime

		request := &entities.ListProjectRequest{
			UserID: "testUID",
			Pagination: &entities.Pagination{
				Page:  0,
				Limit: 15,
			},
			Sort: &entities.SortInput{
				Field:     &fieldName,
				Ascending: nil,
			},
			Filter: &entities.ListProjectInputFilter{
				CreatedByMe:     nil,
				InvitedByOthers: nil,
				ProjectName:     nil,
			},
		}

		service.On("FindUserByUsername", "testUser1").Return(user, nil)
		service.On("GetProjectsByUserID", request).Return(response, nil)

		rest.GetUserWithProject(service)(c)

		assert.Equal(t, http.StatusOK, f.Code)
	})

	t.Run("Successfully retrieve user with projects if logged user has admin role", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		username := "testUser"
		w := httptest.NewRecorder()
		c := GetTestGinContext(w)
		c.Params = gin.Params{
			{"username", username},
		}
		c.Set("username", "adminusername")
		c.Set("role", string(entities.RoleAdmin))

		user := &entities.User{
			ID:       "testUID",
			Username: "testUser",
			Email:    "test@example.com",
			Role:     entities.RoleAdmin,
		}
		response := &entities.ListProjectResponse{}

		fieldName := entities.ProjectSortingFieldTime

		request := &entities.ListProjectRequest{
			UserID: "testUID",
			Pagination: &entities.Pagination{
				Page:  0,
				Limit: 15,
			},
			Sort: &entities.SortInput{
				Field:     &fieldName,
				Ascending: nil,
			},
			Filter: &entities.ListProjectInputFilter{
				CreatedByMe:     nil,
				InvitedByOthers: nil,
				ProjectName:     nil,
			},
		}

		service.On("FindUserByUsername", "testUser").Return(user, nil)
		service.On("GetProjectsByUserID", request).Return(response, nil)

		rest.GetUserWithProject(service)(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestGetProjectsByUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Failed with invalid data", func(t *testing.T) {

		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("uid", "testUserID")

		response := &entities.ListProjectResponse{}

		fieldName := entities.ProjectSortingFieldTime

		request := &entities.ListProjectRequest{
			UserID: "testUserID",
			Pagination: &entities.Pagination{
				Page:  0,
				Limit: 15,
			},
			Sort: &entities.SortInput{
				Field:     &fieldName,
				Ascending: nil,
			},
			Filter: &entities.ListProjectInputFilter{
				CreatedByMe:     nil,
				InvitedByOthers: nil,
				ProjectName:     nil,
			},
		}

		service := new(mocks.MockedApplicationService)
		service.On("GetProjectsByUserID", request).Return(response, errors.New("Failed"))
		rest.GetProjectsByUserID(service)(ctx)
		assert.Equal(t, utils.ErrorStatusCodes[utils.ErrServerError], w.Code)
	})

	t.Run("Successful retrieve of project", func(t *testing.T) {

		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("uid", "testUserID")
		projects := []*entities.Project{
			{
				ID:   "testProjectID",
				Name: "Test Project",
			},
		}

		response := &entities.ListProjectResponse{
			Projects: projects,
		}

		fieldName := entities.ProjectSortingFieldTime

		request := &entities.ListProjectRequest{
			UserID: "testUserID",
			Pagination: &entities.Pagination{
				Page:  0,
				Limit: 15,
			},
			Sort: &entities.SortInput{
				Field:     &fieldName,
				Ascending: nil,
			},
			Filter: &entities.ListProjectInputFilter{
				CreatedByMe:     nil,
				InvitedByOthers: nil,
				ProjectName:     nil,
			},
		}

		service := new(mocks.MockedApplicationService)
		service.On("GetProjectsByUserID", request).Return(response, nil)
		rest.GetProjectsByUserID(service)(ctx)
		assert.Equal(t, http.StatusOK, w.Code)
	})

}

func TestGetProject(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Run("unauthorized request to Project", func(t *testing.T) {
		projectID := "testProjectID"
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("uid", projectID)
		ctx.Set("role", string(entities.RoleUser))
		service := new(mocks.MockedApplicationService)
		project := &entities.Project{
			ID:   "testProjectID",
			Name: "Test Project",
		}
		user := &entities.User{
			ID:   "testProjectID",
			Name: "Test Project",
		}

		service.On("GetProjectByProjectID", projectID).Return(project, errors.New("Failed"))
		service.On("GetUser", projectID).Return(user, errors.New("Failed"))
		rest.GetProject(service)(ctx)

		assert.Equal(t, utils.ErrorStatusCodes[utils.ErrUnauthorized], w.Code)
	})

	t.Run("Successful to find Project", func(t *testing.T) {
		projectID := "testUserID"
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("uid", projectID)
		ctx.Set("role", string(entities.RoleAdmin))
		service := new(mocks.MockedApplicationService)
		project := &entities.Project{
			ID:   "testProjectID",
			Name: "Test Project",
		}
		user := &entities.User{
			ID:   "testUserID",
			Name: "Test User",
		}
		projects := []*entities.Project{
			{
				ID:   "testProjectID",
				Name: "Test Project",
			},
		}
		expectedFilter := primitive.D{
			primitive.E{
				Key:   "_id",
				Value: "",
			},
			primitive.E{
				Key: "members",
				Value: primitive.D{
					primitive.E{
						Key: "$elemMatch",
						Value: primitive.D{
							primitive.E{
								Key:   "user_id",
								Value: "testUserID",
							},
							primitive.E{
								Key: "role",
								Value: primitive.D{
									primitive.E{
										Key:   "$in",
										Value: []string{"Owner", "Viewer", "Executor", "Editor"},
									},
								},
							},
							primitive.E{
								Key:   "invitation",
								Value: "Accepted",
							},
						},
					},
				},
			},
		}

		service.On("GetProjectByProjectID", "").Return(project, nil)
		service.On("GetUser", projectID).Return(user, nil)
		service.On("GetProjects", expectedFilter).Return(projects, nil)
		rest.GetProject(service)(ctx)

		assert.Equal(t, 200, w.Code)
	})

}

func memberRbacFilter(projectID, uid string, roles []string, invitation string) primitive.D {
	return primitive.D{
		primitive.E{Key: "_id", Value: projectID},
		primitive.E{Key: "members", Value: primitive.D{
			primitive.E{Key: "$elemMatch", Value: primitive.D{
				primitive.E{Key: "user_id", Value: uid},
				primitive.E{Key: "role", Value: primitive.D{
					primitive.E{Key: "$in", Value: roles},
				}},
				primitive.E{Key: "invitation", Value: invitation},
			}},
		}},
	}
}

func TestInvitationHandlersActOnTheCaller(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		projectID = "testProjectID"
		callerUID = "callerUID"
		victimUID = "ownerUID"
	)

	tests := []struct {
		name               string
		handler            func(services.ApplicationService) gin.HandlerFunc
		roles              []string
		invitation         string
		expectedInvitation entities.Invitation
	}{
		{
			name:               "accept_invitation",
			handler:            rest.AcceptInvitation,
			roles:              []string{"Owner", "Viewer", "Executor", "Editor"},
			invitation:         string(entities.PendingInvitation),
			expectedInvitation: entities.AcceptedInvitation,
		},
		{
			name:               "decline_invitation",
			handler:            rest.DeclineInvitation,
			roles:              []string{"Owner", "Viewer", "Executor", "Editor"},
			invitation:         string(entities.PendingInvitation),
			expectedInvitation: entities.DeclinedInvitation,
		},
		{
			name:               "leave_project",
			handler:            rest.LeaveProject,
			roles:              []string{"Owner", "Viewer", "Executor", "Editor"},
			invitation:         string(entities.AcceptedInvitation),
			expectedInvitation: entities.ExitedProject,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := new(mocks.MockedApplicationService)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"projectID":"`+projectID+`","userID":"`+victimUID+`"}`))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set("uid", callerUID)

			service.On("GetUser", callerUID).Return(&entities.User{ID: callerUID}, nil)
			service.On("GetProjects", memberRbacFilter(projectID, callerUID, tt.roles, tt.invitation)).
				Return([]*entities.Project{{ID: projectID}}, nil)
			service.On("UpdateInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

			tt.handler(service)(c)

			assert.Equal(t, http.StatusOK, w.Code)
			service.AssertCalled(t, "UpdateInvite", projectID, callerUID, tt.expectedInvitation,
				(*entities.MemberRole)(nil))
			service.AssertNotCalled(t, "UpdateInvite", projectID, victimUID, tt.expectedInvitation,
				(*entities.MemberRole)(nil))
		})
	}
}

func TestGetProjectStats(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("non admin caller is denied without reading project stats", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("role", string(entities.RoleUser))

		service := new(mocks.MockedApplicationService)
		service.On("GetProjectStats").Return([]*entities.ProjectStats{
			{Name: "other-tenant-project", ProjectID: "other-tenant-project-id"},
		}, nil)

		rest.GetProjectStats(service)(ctx)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.NotContains(t, w.Body.String(), "other-tenant-project")
		service.AssertNotCalled(t, "GetProjectStats")
	})

	t.Run("admin caller receives project stats", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("role", string(entities.RoleAdmin))

		service := new(mocks.MockedApplicationService)
		service.On("GetProjectStats").Return([]*entities.ProjectStats{
			{Name: "test-project", ProjectID: "test-project-id"},
		}, nil)

		rest.GetProjectStats(service)(ctx)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "test-project")
		service.AssertExpectations(t)
	})
}

func execProjectPost(
	t *testing.T,
	handler func(services.ApplicationService) gin.HandlerFunc,
	service services.ApplicationService,
	callerUID string,
	payload map[string]interface{},
) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("uid", callerUID)

	handler(service)(c)
	return w
}

func TestLeaveProject(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const projectID = "proj-1"
	leaveRoles := validations.MutationRbacRules["leaveProject"]

	t.Run("fails when only one owner exists with explicit role=Owner", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.LeaveProject, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
			"role":      entities.RoleOwner,
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		service.AssertNotCalled(t, "UpdateInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("fails when only one owner exists even if role is omitted in request body", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		editorC := &entities.Member{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, editorC}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.LeaveProject, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		service.AssertNotCalled(t, "UpdateInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("fails when only one accepted owner exists and other owner invitation is pending", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		pendingOwnerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.PendingInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, pendingOwnerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.LeaveProject, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		service.AssertNotCalled(t, "UpdateInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("succeeds when two or more active owners exist", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("UpdateInvite", projectID, "owner-a", entities.ExitedProject, (*entities.MemberRole)(nil)).Return(nil)

		w := execProjectPost(t, rest.LeaveProject, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
			"role":      entities.RoleOwner,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		service.AssertCalled(t, "UpdateInvite", projectID, "owner-a", entities.ExitedProject, (*entities.MemberRole)(nil))
	})

	t.Run("returns 400 when concurrent leave leaves caller as the last owner", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("UpdateInvite", projectID, "owner-a", entities.ExitedProject, (*entities.MemberRole)(nil)).
			Return(utils.ErrLastProjectOwner)

		w := execProjectPost(t, rest.LeaveProject, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, strings.ToLower(w.Body.String()), "owner")
	})

	t.Run("succeeds when non-owner leaves even if only one owner exists", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		editorC := &entities.Member{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, editorC}}

		service.On("GetUser", "editor-c").Return(&entities.User{ID: "editor-c"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "editor-c", leaveRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("UpdateInvite", projectID, "editor-c", entities.ExitedProject, (*entities.MemberRole)(nil)).Return(nil)

		w := execProjectPost(t, rest.LeaveProject, service, "editor-c", map[string]interface{}{
			"projectID": projectID,
			"userID":    "editor-c",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		service.AssertCalled(t, "UpdateInvite", projectID, "editor-c", entities.ExitedProject, (*entities.MemberRole)(nil))
	})
}

func TestUpdateMemberRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const projectID = "proj-1"
	ownerRoles := validations.MutationRbacRules["updateMemberRole"]

	t.Run("owner can change lower role member permissions", func(t *testing.T) {
		cases := []struct {
			name    string
			newRole entities.MemberRole
		}{
			{"Editor to Executor", entities.RoleExecutor},
			{"Editor to Viewer", entities.RoleViewer},
			{"Editor to Owner", entities.RoleOwner},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				editorC := &entities.Member{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.AcceptedInvitation}
				proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, editorC}}
				role := tc.newRole

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)
				service.On("UpdateMemberRole", projectID, "editor-c", &role).Return(nil)

				w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    "editor-c",
					"role":      tc.newRole,
				})

				assert.Equal(t, http.StatusOK, w.Code)
				service.AssertCalled(t, "UpdateMemberRole", projectID, "editor-c", &role)
			})
		}
	})

	t.Run("owner can demote another owner when multiple owners exist", func(t *testing.T) {
		for _, targetRole := range []entities.MemberRole{entities.RoleEditor, entities.RoleExecutor, entities.RoleViewer} {
			t.Run("Owner to "+string(targetRole), func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}
				role := targetRole

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)
				service.On("UpdateMemberRole", projectID, "owner-b", &role).Return(nil)

				w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    "owner-b",
					"role":      targetRole,
				})

				assert.Equal(t, http.StatusOK, w.Code)
				service.AssertCalled(t, "UpdateMemberRole", projectID, "owner-b", &role)
			})
		}
	})

	t.Run("owner can demote themselves when multiple owners exist", func(t *testing.T) {
		for _, targetRole := range []entities.MemberRole{entities.RoleEditor, entities.RoleExecutor, entities.RoleViewer} {
			t.Run("Owner to "+string(targetRole), func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}
				role := targetRole

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)
				service.On("UpdateMemberRole", projectID, "owner-a", &role).Return(nil)

				w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    "owner-a",
					"role":      targetRole,
				})

				assert.Equal(t, http.StatusOK, w.Code)
				service.AssertCalled(t, "UpdateMemberRole", projectID, "owner-a", &role)
			})
		}
	})

	t.Run("sole owner cannot demote themselves", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		editorC := &entities.Member{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, editorC}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
			"role":      entities.RoleEditor,
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, strings.ToLower(w.Body.String()), "owner")
		service.AssertNotCalled(t, "UpdateMemberRole", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("sole owner re-selecting Owner succeeds as no-op", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
			"role":      entities.RoleOwner,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		service.AssertNotCalled(t, "UpdateMemberRole", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("fails when target user is not an accepted member of the project", func(t *testing.T) {
		cases := []struct {
			name     string
			members  []*entities.Member
			targetID string
		}{
			{
				name: "missing member",
				members: []*entities.Member{
					{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
				},
				targetID: "outsider-d",
			},
			{
				name: "exited member",
				members: []*entities.Member{
					{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
					{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.ExitedProject},
				},
				targetID: "editor-c",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				proj := &entities.Project{ID: projectID, Members: tc.members}

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)

				w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    tc.targetID,
					"role":      entities.RoleViewer,
				})

				assert.Equal(t, http.StatusBadRequest, w.Code)
				assert.NotContains(t, strings.ToLower(w.Body.String()), "owner")
				service.AssertNotCalled(t, "UpdateMemberRole", mock.Anything, mock.Anything, mock.Anything)
			})
		}
	})

	t.Run("returns 400 when concurrent update triggers last-owner or missing-member error", func(t *testing.T) {
		cases := []struct {
			name          string
			serviceErr    error
			expectContain string
			expectExclude string
		}{
			{
				name:          "last owner race error",
				serviceErr:    utils.ErrLastProjectOwner,
				expectContain: "owner",
			},
			{
				name:          "concurrently removed member error",
				serviceErr:    utils.ErrProjectMemberNotFound,
				expectExclude: "owner",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
				proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}
				role := entities.RoleEditor

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)
				service.On("UpdateMemberRole", projectID, "owner-b", &role).Return(tc.serviceErr)

				w := execProjectPost(t, rest.UpdateMemberRole, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    "owner-b",
					"role":      entities.RoleEditor,
				})

				assert.Equal(t, http.StatusBadRequest, w.Code)
				if tc.expectContain != "" {
					assert.Contains(t, strings.ToLower(w.Body.String()), tc.expectContain)
				}
				if tc.expectExclude != "" {
					assert.NotContains(t, strings.ToLower(w.Body.String()), tc.expectExclude)
				}
			})
		}
	})

	t.Run("non-owner cannot update member role", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		service.On("GetUser", "editor-c").Return(&entities.User{ID: "editor-c"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "editor-c", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{}, nil)

		w := execProjectPost(t, rest.UpdateMemberRole, service, "editor-c", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
			"role":      entities.RoleViewer,
		})

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		service.AssertNotCalled(t, "UpdateMemberRole", mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestRemoveInvitation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const projectID = "proj-1"
	ownerRoles := validations.MutationRbacRules["removeInvitation"]

	t.Run("co-owner can remove another accepted owner", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("RemoveInvitation", projectID, "owner-b", entities.AcceptedInvitation).Return(nil)

		w := execProjectPost(t, rest.RemoveInvitation, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-b",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		service.AssertCalled(t, "RemoveInvitation", projectID, "owner-b", entities.AcceptedInvitation)
	})

	t.Run("sole active owner can cancel a pending owner invitation", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		pendingOwnerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.PendingInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, pendingOwnerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("RemoveInvitation", projectID, "owner-b", entities.PendingInvitation).Return(nil)

		w := execProjectPost(t, rest.RemoveInvitation, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-b",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		service.AssertCalled(t, "RemoveInvitation", projectID, "owner-b", entities.PendingInvitation)
	})

	t.Run("returns 400 when target user is not in project or already exited", func(t *testing.T) {
		cases := []struct {
			name     string
			members  []*entities.Member
			targetID string
		}{
			{
				name: "missing member",
				members: []*entities.Member{
					{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
				},
				targetID: "outsider-d",
			},
			{
				name: "exited member",
				members: []*entities.Member{
					{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
					{UserID: "editor-c", Role: entities.RoleEditor, Invitation: entities.ExitedProject},
				},
				targetID: "editor-c",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				service := new(mocks.MockedApplicationService)
				proj := &entities.Project{ID: projectID, Members: tc.members}

				service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
				service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
					Return([]*entities.Project{proj}, nil)

				w := execProjectPost(t, rest.RemoveInvitation, service, "owner-a", map[string]interface{}{
					"projectID": projectID,
					"userID":    tc.targetID,
				})

				assert.Equal(t, http.StatusBadRequest, w.Code)
				assert.NotContains(t, strings.ToLower(w.Body.String()), "owner")
				service.AssertNotCalled(t, "RemoveInvitation", mock.Anything, mock.Anything, mock.Anything)
			})
		}
	})

	t.Run("returns 400 when concurrent removal leaves target as the last owner", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)
		service.On("RemoveInvitation", projectID, "owner-b", entities.AcceptedInvitation).
			Return(utils.ErrLastProjectOwner)

		w := execProjectPost(t, rest.RemoveInvitation, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-b",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, strings.ToLower(w.Body.String()), "owner")
	})

	t.Run("owner cannot remove themselves via remove_invitation", func(t *testing.T) {
		service := new(mocks.MockedApplicationService)
		ownerA := &entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		ownerB := &entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation}
		proj := &entities.Project{ID: projectID, Members: []*entities.Member{ownerA, ownerB}}

		service.On("GetUser", "owner-a").Return(&entities.User{ID: "owner-a"}, nil)
		service.On("GetProjects", memberRbacFilter(projectID, "owner-a", ownerRoles, string(entities.AcceptedInvitation))).
			Return([]*entities.Project{proj}, nil)

		w := execProjectPost(t, rest.RemoveInvitation, service, "owner-a", map[string]interface{}{
			"projectID": projectID,
			"userID":    "owner-a",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Leave Project")
		service.AssertNotCalled(t, "RemoveInvitation", mock.Anything, mock.Anything, mock.Anything)
	})
}
