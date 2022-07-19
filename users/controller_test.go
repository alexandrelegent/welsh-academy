package users_test

import (
	"bytes"
	"encoding/json"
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
	HashPassword = "f1d0ab3e5d677dbf3839e506c95e9a35c657e99ae500a739475e6fbc4d3367fe3864966b040089059876befe188394343a60ef8bf807470cdfa5089a86f758ac"
)

func TestGetUser(t *testing.T) {
	// todo maybe I will need some log message to know what have failed
	db := configurations.WelshDatabase()
	server := configurations.WelshServer()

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
			username: configurations.BasicUsername,
			id:       configurations.BasicID,
			expected: func() users.User {
				return users.User{
					ID:       uuid.MustParse(configurations.BasicID),
					Username: configurations.BasicUsername,
					Password: HashPassword,
					Role:     users.Basic,
				}
			}(),
		},
		{
			name:     "should retrieve any user",
			status:   http.StatusOK,
			username: configurations.AdminUsername,
			id:       configurations.BasicID,
			expected: func() users.User {
				return users.User{
					ID:       uuid.MustParse(configurations.BasicID),
					Username: configurations.BasicUsername,
					Password: HashPassword,
					Role:     users.CheddarLover,
				}
			}(),
		},
		{
			name:     "should return an unauthorized mistake",
			status:   http.StatusUnauthorized,
			username: "",
			id:       configurations.BasicID,
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       configurations.BasicID,
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUsername,
			id:       configurations.CheddarLoverID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: configurations.CheddarLoverUsername,
			id:       configurations.BasicID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have a not found mistake",
			status:   http.StatusNotFound,
			username: configurations.AdminUsername,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, "/users", nil)
			utils.AssertNoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, configurations.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			// validating response
			if tc.status == http.StatusOK {
				var response users.UserResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				utils.AssertEq(t, tc.expected.ID, response.ID)
				utils.AssertEq(t, tc.expected.Username, response.Username)
				utils.AssertEq(t, tc.expected.Role, response.Role)

				var user users.User
				result := db.First(&user, response.ID)
				utils.AssertNoError(t, result.Error)
				utils.AssertEq(t, tc.expected.Username, user.Username)
				utils.AssertEq(t, tc.expected.Password, user.Password)
				utils.AssertEq(t, tc.expected.Role, user.Role)

				return
			}

			// validating mistake
			var mistake mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &mistake)
			utils.AssertEq(t, &tc.mistake.Error, &mistake.Error)
			utils.AssertEq(t, &tc.mistake.Description, &mistake.Description)
			utils.AssertEq(t, len(tc.mistake.Details), len(mistake.Details))

			// todo find the correct detail to test (because details can be out of order)
			for i := range tc.mistake.Details {
				utils.AssertEq(t, &tc.mistake.Details[i].Error, &mistake.Details[i].Error)
				utils.AssertEq(t, &tc.mistake.Details[i].Description, &mistake.Details[i].Description)
				utils.AssertEq(t, &tc.mistake.Details[i].Field, &mistake.Details[i].Field)
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	// todo maybe I will need some log message to know what have failed
	db := configurations.WelshDatabase()
	server := configurations.WelshServer()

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
			username: configurations.AdminUsername,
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
			username: configurations.AdminUsername,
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
			name:     "should return an unauthorized mistake (no auth)",
			status:   http.StatusUnauthorized,
			username: "",
			request:  users.NewUserRequest{},
			expected: users.User{},
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			request:  users.NewUserRequest{},
			expected: users.User{},
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUsername,
			request:  users.NewUserRequest{},
			expected: users.User{},
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a forbidden mistake (cheddar lover user)",
			status:   http.StatusForbidden,
			username: configurations.CheddarLoverUsername,
			request:  users.NewUserRequest{},
			expected: users.User{},
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should have an invalid username",
			status:   http.StatusBadRequest,
			username: configurations.AdminUsername,
			request: users.NewUserRequest{
				Username: "",
				Password: HashPassword,
			},
			expected: users.User{},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_USERNAME",
				Description: "username should not be empty or invalid",
				// seems weird, but it's the only trick I know to "inline" a constant ref
				Field: func() *string {
					field := "username"
					return &field
				}(),
			}),
		},
		{
			name:     "should have an invalid password",
			status:   http.StatusBadRequest,
			username: configurations.AdminUsername,
			request: users.NewUserRequest{
				Username: "invalid_password",
				Password: "",
			},
			expected: users.User{},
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
			username: configurations.AdminUsername,
			request: users.NewUserRequest{
				Username: "",
				Password: "",
			},
			expected: users.User{},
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
				utils.AssertEq(t, tc.expected.Username, response.Username)
				utils.AssertEq(t, tc.expected.Role, response.Role)

				var user users.User
				result := db.First(&user, response.ID)
				utils.AssertNoError(t, result.Error)
				utils.AssertEq(t, tc.expected.Username, user.Username)
				utils.AssertEq(t, tc.expected.Password, user.Password)
				utils.AssertEq(t, tc.expected.Role, user.Role)

				return
			}

			// validating mistake
			var mistake mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &mistake)
			utils.AssertEq(t, &tc.mistake.Error, &mistake.Error)
			utils.AssertEq(t, &tc.mistake.Description, &mistake.Description)
			utils.AssertEq(t, len(tc.mistake.Details), len(mistake.Details))

			// todo find the correct detail to test (because details can be out of order)
			for i := range tc.mistake.Details {
				utils.AssertEq(t, &tc.mistake.Details[i].Error, &mistake.Details[i].Error)
				utils.AssertEq(t, &tc.mistake.Details[i].Description, &mistake.Details[i].Description)
				utils.AssertEq(t, &tc.mistake.Details[i].Field, &mistake.Details[i].Field)
			}
		})
	}
}
