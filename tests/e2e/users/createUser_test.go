package users

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/bittukr20/go-gin-boilerplate/tests/e2e/testutil"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func buildCreateUserBody(fullName string) map[string]interface{} {
	return map[string]interface{}{
		"full_name": fullName,
		"phone_number": map[string]interface{}{
			"country_code": "+91",
			"number":       "9876543210",
		},
	}
}

func uniqueUserName() string {
	return fmt.Sprintf("e2e-user-%s", uuid.NewString()[:8])
}

func TestCreateUser_StoresTheUser(t *testing.T) {
	t.Parallel()
	fullName := uniqueUserName()

	resp, body := testutil.PostJSON(t, "/v1/users", buildCreateUserBody(fullName))

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	userID, ok := body["user_id"].(string)
	assert.True(t, ok, "user_id must be a string")
	storedName := testutil.QueryString(t, `SELECT full_name FROM "user" WHERE id = $1`, userID)
	assert.Equal(t, fullName, storedName)
}

func TestCreateUser_ValidationError(t *testing.T) {
	t.Parallel()
	invalidBody := map[string]interface{}{"full_name": "short"}

	resp, body := testutil.PostJSON(t, "/v1/users", invalidBody)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	expected := testutil.LoadMockJSON(t, "__mocks__/create_user_validation_error.response.mock.json")
	testutil.AssertJSONEqual(t, expected, body)
}

func TestCreateUser_DuplicateName(t *testing.T) {
	t.Parallel()

	resp, body := testutil.PostJSON(t, "/v1/users", buildCreateUserBody("Seeded User Existing"))

	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	expected := testutil.LoadMockJSON(t, "__mocks__/create_user_duplicate_name.response.mock.json")
	testutil.AssertJSONEqual(t, expected, body)
}

func TestCreateUser_RejectsUnknownFieldAndStoresNothing(t *testing.T) {
	t.Parallel()
	fullName := uniqueUserName()
	requestBody := buildCreateUserBody(fullName)
	requestBody["nickname"] = "not allowed"

	resp, body := testutil.PostJSON(t, "/v1/users", requestBody)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	expected := testutil.LoadMockJSON(t, "__mocks__/create_user_unknown_field.response.mock.json")
	testutil.AssertJSONEqual(t, expected, body)
	storedCount := testutil.QueryString(t, `SELECT count(*)::text FROM "user" WHERE full_name = $1`, fullName)
	assert.Equal(t, "0", storedCount)
}
