package users_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
)

const (
	HashPassword       = "f1d0ab3e5d677dbf3839e506c95e9a35c657e99ae500a739475e6fbc4d3367fe3864966b040089059876befe188394343a60ef8bf807470cdfa5089a86f758ac"
	UpdateHashPassword = "cd4cef8198a4eb8e5e20aaa217b4cc0fe4f96abcac0b36152270d0ddebd4270a764f725101a470324ccee838741ebb66ed3ba8952ba9e6f135d1f8acc193b823"
)

func TestGetUser(t *testing.T) {
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			username: configurations.BasicUser.Username,
			id:       configurations.BasicUser.ID.String(),
			expected: func() users.User {
				return users.User{
					ID:       uuid.MustParse(configurations.BasicUser.ID.String()),
					Username: configurations.BasicUser.Username,
					Password: HashPassword,
					Role:     users.Basic,
				}
			}(),
		},
		{
			name:     "should retrieve any user",
			status:   http.StatusOK,
			username: configurations.AdminUser.Username,
			id:       configurations.BasicUser.ID.String(),
			expected: func() users.User {
				return users.User{
					ID:       uuid.MustParse(configurations.BasicUser.ID.String()),
					Username: configurations.BasicUser.Username,
					Password: HashPassword,
					Role:     users.CheddarLover,
				}
			}(),
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
			id:      configurations.BasicUser.ID.String(),
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       configurations.BasicUser.ID.String(),
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUser.Username,
			id:       configurations.CheddarLoverUser.ID.String(),
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: configurations.CheddarLoverUser.Username,
			id:       configurations.BasicUser.ID.String(),
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have a not found mistake",
			status:   http.StatusNotFound,
			username: configurations.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			utils.AssertNoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, configurations.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				result := db.First(&user, response.ID)
				utils.AssertNoError(t, result.Error)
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
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			username: configurations.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "basic_user",
				Password: "password",
			},
			expected: users.User{
				Username: "basic_user",
				Password: HashPassword,
				Role:     users.Basic,
			},
		},
		{
			name:     "should create a user with a non basic role",
			status:   http.StatusCreated,
			username: configurations.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "non_basic_user",
				Password: HashPassword,
				Role:     users.CheddarLover,
			},
			expected: users.User{
				Username: "non_basic_user",
				Password: HashPassword,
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
			username: configurations.BasicUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: configurations.CheddarLoverUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have an invalid username",
			status:   http.StatusBadRequest,
			username: configurations.AdminUser.Username,
			request: users.NewUserRequest{
				Username: "",
				Password: HashPassword,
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
			username: configurations.AdminUser.Username,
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
			username: configurations.AdminUser.Username,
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
			body, err := json.Marshal(tc.request)
			utils.AssertNoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
			utils.AssertNoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, configurations.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			// validating response
			if tc.status == http.StatusCreated {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				result := db.First(&user, response.ID)
				utils.AssertNoError(t, result.Error)
				assertUser(t, tc.expected, user)

				return
			}

			// validating response
			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestUpdateUser(t *testing.T) {
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			status:   http.StatusCreated,
			username: configurations.BasicUser.Username,
			id:       configurations.BasicUser.ID.String(),
			request: users.UpdateUserRequest{
				Password: func() *string {
					password := "update"
					return &password
				}(),
			},
			expected: users.User{
				Username: configurations.BasicUser.Username,
				Password: UpdateHashPassword,
				Role:     users.Basic,
			},
		},
		{
			name:     "should update another user password and role",
			status:   http.StatusCreated,
			username: configurations.AdminUser.Username,
			id:       configurations.BasicUser.ID.String(),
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
				Username: configurations.BasicUser.Username,
				Password: UpdateHashPassword,
				Role:     users.CheddarLover,
			},
		},
		{
			name:     "should return an unauthorized mistake (no auth)",
			status:   http.StatusUnauthorized,
			id:       configurations.BasicUser.ID.String(),
			username: "",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			id:       configurations.BasicUser.ID.String(),
			username: "some_unknown",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (non admin user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUser.Username,
			id:       configurations.CheddarLoverUser.ID.String(),
			request: users.UpdateUserRequest{
				Password: func() *string {
					password := "update"
					return &password
				}(),
				Role: func() *users.Role {
					role := users.Basic
					return &role
				}(),
			},
			mistake: *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: configurations.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.request)
			utils.AssertNoError(t, err)

			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodPut, endpoint, bytes.NewBuffer(body))
			utils.AssertNoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, configurations.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				assertUserResponse(t, tc.expected, response)

				var user users.User
				result := db.First(&user, response.ID)
				utils.AssertNoError(t, result.Error)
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
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			username: configurations.AdminUser.Username,
			id:       configurations.BasicUser.ID.String(),
		},
		{
			name:     "should return an unauthorized mistake (no auth)",
			status:   http.StatusUnauthorized,
			id:       configurations.BasicUser.ID.String(),
			username: "",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			id:       configurations.BasicUser.ID.String(),
			username: "some_unknown",
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (non admin user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUser.Username,
			id:       configurations.CheddarLoverUser.ID.String(),
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: configurations.AdminUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := fmt.Sprintf("/users/%s", tc.id)
			req, err := http.NewRequest(http.MethodPut, endpoint, nil)
			utils.AssertNoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, configurations.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				var user users.User
				result := db.Unscoped().First(&user, tc.id)
				utils.AssertNoError(t, result.Error)

				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func assertUser(t *testing.T, expected, actual users.User) {
	utils.AssertEq(t, expected.ID, actual.ID)
	utils.AssertEq(t, expected.Username, actual.Username)
	utils.AssertEq(t, expected.Password, actual.Password)
	utils.AssertEq(t, expected.Role, actual.Role)
}

func assertUserResponse(t *testing.T, expected users.User, actual users.UserResponse) {
	utils.AssertEq(t, expected.ID, actual.ID)
	utils.AssertEq(t, expected.Username, actual.Username)
	utils.AssertEq(t, expected.Role, actual.Role)
}
