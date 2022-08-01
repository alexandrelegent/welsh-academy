package ingredients_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/tests"
	"gitlab.com/alegent/welsh-academy/utils"
)

func TestGetIngredients(t *testing.T) {
	tcs := []struct {
		name     string
		queries  map[string]string
		expected []ingredients.Ingredient
	}{
		{
			name: "should retrieve ingredients lists",
			expected: []ingredients.Ingredient{
				tests.BreadBunIngredient,
				tests.CheddarIngredient,
				tests.FriesIngredient,
				tests.SteakIngredient,
			},
		},
		{
			name: "should retrieve a smaller page of ingredients",
			queries: map[string]string{
				"length": "1",
			},
			expected: []ingredients.Ingredient{
				tests.CheddarIngredient,
			},
		},
		{
			name: "should retrieve a different offset page of ingredients",
			queries: map[string]string{
				"length": "1",
				"offset": "2",
			},
			expected: []ingredients.Ingredient{
				tests.BreadBunIngredient,
			},
		},
		{
			name: "should return a filtered list of ingredients",
			queries: map[string]string{
				"s": "ched",
			},
			expected: []ingredients.Ingredient{
				tests.CheddarIngredient,
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			req, err := http.NewRequest(http.MethodGet, "/ingredients", nil)
			assert.NoError(t, err)

			queries := req.URL.Query()

			for key, value := range tc.queries {
				queries.Add(key, value)
			}

			req.URL.RawQuery = queries.Encode()
			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, http.StatusOK, status)

			var responses []ingredients.IngredientResponse
			err = json.Unmarshal(res.Body.Bytes(), &responses)
			assert.NoError(t, err)
			assert.Equal(t, len(tc.expected), len(responses))

			for _, expected := range tc.expected {
				actual := utils.First(responses, func(ingredient *ingredients.IngredientResponse) bool {
					return expected.ID == ingredient.ID
				})

				assertIngredientResponse(t, expected, *actual)
			}
		})
	}
}

func TestGetIngredient(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		id       string
		expected ingredients.Ingredient
		mistake  mistake.Mistake
	}{
		{
			name:     "should retrieve an ingredient",
			status:   http.StatusOK,
			id:       tests.BreadBunIngredient.ID,
			expected: tests.BreadBunIngredient,
		},
		{
			name:    "should return a not found mistake",
			status:  http.StatusNotFound,
			id:      uuid.NewString(),
			mistake: *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			endpoint := fmt.Sprintf("/ingredients/%s", tc.id)
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response ingredients.IngredientResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertIngredientResponse(t, tc.expected, response)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestNewIngredient(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		request  ingredients.NewIngredientRequest
		expected ingredients.Ingredient
		mistake  mistake.Mistake
	}{
		{
			name:     "should create an ingredient (cheddar lover)",
			status:   http.StatusCreated,
			username: tests.CheddarLoverUser.Username,
			request: ingredients.NewIngredientRequest{
				Name: "Guacamole",
				IsGlutenFree: func() *bool {
					isGlutenFree := true
					return &isGlutenFree
				}(),
			},
			expected: ingredients.Ingredient{
				Name:         "Guacamole",
				IsGlutenFree: true,
				CreatedBy:    tests.CheddarLoverUser.ID,
			},
		},
		{
			name:     "should create an ingredient (admin)",
			status:   http.StatusCreated,
			username: tests.AdminUser.Username,
			request: ingredients.NewIngredientRequest{
				Name: "Guacamole",
				IsGlutenFree: func() *bool {
					isGlutenFree := true
					return &isGlutenFree
				}(),
			},
			expected: ingredients.Ingredient{
				Name:         "Guacamole",
				IsGlutenFree: true,
				CreatedBy:    tests.AdminUser.ID,
			},
		},
		{
			name:     "should create a none gluten free ingredient (default)",
			status:   http.StatusCreated,
			username: tests.CheddarLoverUser.Username,
			request: ingredients.NewIngredientRequest{
				Name: "Guacamole",
			},
			expected: ingredients.Ingredient{
				Name:         "Guacamole",
				IsGlutenFree: false,
				CreatedBy:    tests.CheddarLoverUser.ID,
			},
		},
		{
			name:    "should return an unauthorized mistake",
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
			username: tests.BasicUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a bad request mistake (invalid name)",
			status:   http.StatusBadRequest,
			username: tests.CheddarLoverUser.Username,
			request: ingredients.NewIngredientRequest{
				Name: "",
			},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_NAME",
				Description: "'name' cannot be empty or invalid",
				Field: func() *string {
					field := "name"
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

			req, err := http.NewRequest(http.MethodPost, "/ingredients", bytes.NewBuffer(body))
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, tests.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusCreated {
				var response ingredients.IngredientResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertIngredientResponse(t, tc.expected, response)

				var ingredient ingredients.Ingredient
				result := db.Where(ingredients.Ingredient{ID: response.ID}).First(&ingredient)
				assert.NoError(t, result.Error)
				assertIngredient(t, tc.expected, ingredient)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestDeleteIngredient(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		id       string
		mistake  mistake.Mistake
	}{
		{
			name:     "should delete an ingredient (cheddar lover)",
			status:   http.StatusNoContent,
			username: tests.CheddarLoverUser.Username,
			id:       tests.CheddarIngredient.ID,
		},
		{
			name:     "should delete an ingredient (admin)",
			status:   http.StatusNoContent,
			username: tests.AdminUser.Username,
			id:       tests.BreadBunIngredient.ID,
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
			id:      tests.CheddarIngredient.ID,
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       tests.CheddarIngredient.ID,
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: tests.BasicUser.Username,
			id:       tests.CheddarIngredient.ID,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: tests.CheddarLoverUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			endpoint := fmt.Sprintf("/ingredients/%s", tc.id)
			req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
			assert.NoError(t, err)

			if tc.username != "" {
				req.SetBasicAuth(tc.username, tests.Password)
			}

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				var ingredient ingredients.Ingredient
				result := db.Where(ingredients.Ingredient{ID: tc.id}).First(&ingredient)
				assert.True(t, errors.Is(result.Error, gorm.ErrRecordNotFound))

				exist := db.Unscoped().Where(ingredients.Ingredient{ID: tc.id}).First(&ingredient)
				assert.NoError(t, exist.Error)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func assertIngredient(t *testing.T, expected, actual ingredients.Ingredient) {
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.IsGlutenFree, actual.IsGlutenFree)
	assert.Equal(t, expected.CreatedBy, actual.CreatedBy)
}

func assertIngredientResponse(t *testing.T, expected ingredients.Ingredient, actual ingredients.IngredientResponse) {
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.IsGlutenFree, actual.IsGlutenFree)
	assert.Equal(t, expected.CreatedBy, actual.CreatedBy)
}
