package users_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
)

const (
	UpdateHashPassword = "cd4cef8198a4eb8e5e20aaa217b4cc0fe4f96abcac0b36152270d0ddebd4270a764f725101a470324ccee838741ebb66ed3ba8952ba9e6f135d1f8acc193b823"
)

// todo test /users/:id/starred
// todo test /users/:id/recipes

func TestGetUser(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		id       string
		expected users.User
		mistake  mistake.Mistake
	}{
		{
			name:     "should retrieve itself",
			status:   http.StatusOK,
			username: constants.BasicUser.Username,
			id:       constants.BasicUser.ID,
			expected: constants.BasicUser,
		},
		{
			name:     "should retrieve any user",
			status:   http.StatusOK,
			username: constants.AdminUser.Username,
			id:       constants.CheddarLoverUser.ID,
			expected: constants.CheddarLoverUser,
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
			id:      constants.BasicUser.ID,
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       constants.BasicUser.ID,
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: constants.BasicUser.Username,
			id:       constants.CheddarLoverUser.ID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: constants.CheddarLoverUser.Username,
			id:       constants.BasicUser.ID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have a not found mistake",
			status:   http.StatusNotFound,
			username: constants.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, constants.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				result := db.Where(users.User{ID: response.ID}).First(&user)
				assert.NoError(t, result.Error)
				assertUser(t, tc.expected, user)

				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestNewUser(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		request  users.NewUserRequest
		expected users.User
		mistake  mistake.Mistake
	}{
		{
			name:     "should create a basic user",
			status:   http.StatusCreated,
			username: constants.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "basic_user",
				Password: constants.Password,
			},
			expected: users.User{
				Username: "basic_user",
				Password: constants.HashPassword,
				Role:     users.Basic,
			},
		},
		{
			name:     "should create a user with a non basic role",
			status:   http.StatusCreated,
			username: constants.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "non_basic_user",
				Password: constants.Password,
				Role:     users.CheddarLover,
			},
			expected: users.User{
				Username: "non_basic_user",
				Password: constants.HashPassword,
				Role:     users.CheddarLover,
			},
		},
		{
			name:    "should return an unauthorized mistake (no auth)",
			status:  http.StatusUnauthorized,
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: constants.BasicUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: constants.CheddarLoverUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have an invalid username",
			status:   http.StatusBadRequest,
			username: constants.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "",
				Password: constants.Password,
			},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_USERNAME",
				Description: "username should not be empty or invalid",
				Field: func() *string {
					field := "username"
					return &field
				}(),
			}),
		},
		{
			name:     "should have an invalid password",
			status:   http.StatusBadRequest,
			username: constants.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "invalid_password",
				Password: "",
			},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_PASSWORD",
				Description: "password should not be empty or invalid",
				Field: func() *string {
					field := "password"
					return &field
				}(),
			}),
		},
		{
			name:     "should have multiple errors (username and password)",
			status:   http.StatusBadRequest,
			username: constants.AdminUser.Username,
			mistake: *mistake.New(
				http.StatusBadRequest,
				mistake.MistakeDetail{
					Error:       "INVALID_PASSWORD",
					Description: "password should not be empty or invalid",
					Field: func() *string {
						field := "password"
						return &field
					}(),
				}, mistake.MistakeDetail{
					Error:       "INVALID_USERNAME",
					Description: "username should not be empty or invalid",
					Field: func() *string {
						field := "username"
						return &field
					}(),
				}),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			body, err := json.Marshal(tc.request)
			assert.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, constants.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusCreated {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				result := db.Where(users.User{ID: response.ID}).First(&user)
				assert.NoError(t, result.Error)
				assertUser(t, tc.expected, user)

				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestUpdateUser(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		id       string
		request  users.UpdateUserRequest
		expected users.User
		mistake  mistake.Mistake
	}{
		{
			name:     "should update is own password",
			status:   http.StatusOK,
			username: constants.BasicUser.Username,
			id:       constants.BasicUser.ID,
			request: users.UpdateUserRequest{
				Password: func() *string {
					password := "update"
					return &password
				}(),
			},
			expected: users.User{
				Username: constants.BasicUser.Username,
				Password: UpdateHashPassword,
				Role:     users.Basic,
			},
		},
		{
			name:     "should update another user password and role",
			status:   http.StatusOK,
			username: constants.AdminUser.Username,
			id:       constants.BasicUser.ID,
			request: users.UpdateUserRequest{
				Password: func() *string {
					password := "update"
					return &password
				}(),
				Role: func() *users.Role {
					role := users.CheddarLover
					return &role
				}(),
			},
			expected: users.User{
				Username: constants.BasicUser.Username,
				Password: UpdateHashPassword,
				Role:     users.CheddarLover,
			},
		},
		{
			name:     "should return an unauthorized mistake (no auth)",
			status:   http.StatusUnauthorized,
			id:       constants.BasicUser.ID,
			username: "",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			id:       constants.BasicUser.ID,
			username: "some_unknown",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (non admin user)",
			status:   http.StatusForbidden,
			username: constants.BasicUser.Username,
			id:       constants.CheddarLoverUser.ID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (try to change it's own role)",
			status:   http.StatusForbidden,
			username: constants.CheddarLoverUser.Username,
			id:       constants.CheddarLoverUser.ID,
			request: users.UpdateUserRequest{
				Role: func() *users.Role {
					role := users.Admin
					return &role
				}(),
			},
			mistake: *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: constants.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			body, err := json.Marshal(tc.request)
			assert.NoError(t, err)

			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodPut, endpoint, bytes.NewBuffer(body))
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, constants.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				db = db.Where(users.User{ID: response.ID}).First(&user)
				assert.NoError(t, db.Error)
				assertUser(t, tc.expected, user)

				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		id       string
		mistake  mistake.Mistake
	}{
		{
			name:     "should delete an user",
			status:   http.StatusNoContent,
			username: constants.AdminUser.Username,
			id:       constants.BasicUser.ID,
		},
		{
			name:    "should return an unauthorized mistake (no auth)",
			status:  http.StatusUnauthorized,
			id:      constants.BasicUser.ID,
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			id:       constants.BasicUser.ID,
			username: "some_unknown",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (non admin user)",
			status:   http.StatusForbidden,
			username: constants.BasicUser.Username,
			id:       constants.CheddarLoverUser.ID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: constants.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, constants.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				var user users.User
				result := db.Unscoped().Where(users.User{ID: tc.id}).First(&user)
				assert.NoError(t, result.Error)

				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func assertUser(t *testing.T, expected, actual users.User) {
	assert.Equal(t, expected.Username, actual.Username)
	assert.Equal(t, expected.Password, actual.Password)
	assert.Equal(t, expected.Role, actual.Role)
}

func assertUserResponse(t *testing.T, expected users.User, actual users.UserResponse) {
	assert.Equal(t, expected.Username, actual.Username)
	assert.Equal(t, expected.Role, actual.Role)
}
