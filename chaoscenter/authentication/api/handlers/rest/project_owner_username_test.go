package rest_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/handlers/rest"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/mocks"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateProject_StoresOwnerUsernameAndName(t *testing.T) {
	service := new(mocks.MockedApplicationService)
	service.On("GetUser", "u1").Return(&entities.User{ID: "u1", Username: "jdoe", Name: "John Doe"}, nil)
	service.On("GetProjects", mock.Anything).Return([]*entities.Project{}, nil)
	service.On("CreateProject", mock.MatchedBy(func(p *entities.Project) bool {
		return p.Members[0].Username == "jdoe" && p.Members[0].Name == "John Doe"
	})).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/create_project", strings.NewReader(`{"projectName":"demo"}`))
	c.Set("uid", "u1")
	c.Set("role", "user")

	rest.CreateProject(service)(c)

	assert.Equal(t, http.StatusOK, w.Code)
	service.AssertExpectations(t)
}
