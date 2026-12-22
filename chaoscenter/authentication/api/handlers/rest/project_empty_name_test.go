package rest_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/handlers/rest"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/api/mocks"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestUpdateProjectName_RejectsEmptyName(t *testing.T) {
	// no expectations: the request must be rejected before the service is used
	service := new(mocks.MockedApplicationService)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/update_project_name", strings.NewReader(`{"projectID":"p1","projectName":""}`))
	c.Set("uid", "u1")

	rest.UpdateProjectName(service)(c)

	assert.Equal(t, utils.ErrorStatusCodes[utils.ErrEmptyProjectName], w.Code)
	assert.Contains(t, w.Body.String(), utils.ErrEmptyProjectName.Error())
}
