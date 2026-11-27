package appmiddlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"
	"github.com/bittukr20/go-gin-boilerplate/app/typeParser"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type listQuery struct {
	UserID   string `form:"user_id"   json:"user_id"   binding:"required,uuid"`
	PageSize int    `form:"page_size" json:"page_size" binding:"omitempty,gte=1,lte=50"`
}

func getList(rawQuery string) *httptest.ResponseRecorder {
	logger.Log = zap.NewNop()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestLogger(), errorhandler.CustomErrorHandler())
	router.GET("/list", ParseAndValidateQuery(listQuery{}), func(c *gin.Context) {
		_, query, ok := typeParser.GetQueryData[listQuery](c)
		if !ok {
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": query.UserID, "page_size": query.PageSize})
	})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/list?"+rawQuery, nil))
	return recorder
}

func TestParseAndValidateQuery_PassesTheParsedQueryToTheHandler(t *testing.T) {
	recorder := getList("user_id=a0000001-0000-0000-0000-000000000001&page_size=5")

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"user_id":"a0000001-0000-0000-0000-000000000001","page_size":5}`, recorder.Body.String())
}

func TestParseAndValidateQuery_RejectsAMissingOrInvalidParameter(t *testing.T) {
	missing := getList("page_size=5")
	tooBig := getList("user_id=a0000001-0000-0000-0000-000000000001&page_size=99")

	assert.Equal(t, http.StatusBadRequest, missing.Code)
	assert.Contains(t, missing.Body.String(), `"property":"user_id"`)
	assert.Contains(t, missing.Body.String(), "user_id is required")
	assert.Equal(t, http.StatusBadRequest, tooBig.Code)
	assert.Contains(t, tooBig.Body.String(), "page_size must be less than or equal to 50")
}
