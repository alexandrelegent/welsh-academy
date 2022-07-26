package recipes_test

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
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/utils"
)

// todo do the actual tests

func TestGetRecipes(t *testing.T) {
	db := configurations.WelshDatabase()
	server := configurations.WelshServer(db)
	defer configurations.CloseDatabase(db)

	tcs := []struct {
		name     string
		queries  map[string]string
		expected []recipes.Recipe
	}{
		{
			name:     "should retrieve recipes lists",
			expected: []recipes.Recipe{},
		},
		{
			name: "should retrieve a smaller page of recipes",
			queries: map[string]string{
				"length": "1",
			},
			expected: []recipes.Recipe{},
		},
		{
			name: "should retrieve a different offset page of recipes",
			queries: map[string]string{
				"length": "1",
				"offset": "2",
			},
			expected: []recipes.Recipe{},
		},
		{
			name: "should return a filtered list of recipes",
			queries: map[string]string{
				"s": "ched",
			},
			expected: []recipes.Recipe{},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, "/recipes", nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, http.StatusOK, status)

			var responses []recipes.RecipeResponse
			err = json.Unmarshal(res.Body.Bytes(), &responses)
			assert.NoError(t, err)

			for _, expected := range tc.expected {
				actual := utils.First(responses, func(ingredient recipes.RecipeResponse) bool {
					return expected.ID == ingredient.ID
				})

				assertIngredientResponse(t, expected, *actual)
			}
		})
	}
}

func TestGetIngredient(t *testing.T) {
	db := configurations.WelshDatabase()
	server := configurations.WelshServer(db)
	defer configurations.CloseDatabase(db)

	tcs := []struct {
		name     string
		status   int
		id       string
		expected recipes.Recipe
		mistake  mistake.Mistake
	}{
		{
			name:   "should retrieve an ingredient",
			status: http.StatusOK,
			id:     constants.BreadBunIngredient.ID.String(),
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
			endpoint := fmt.Sprintf("/recipes/%s", tc.id)
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response recipes.RecipeResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertIngredientResponse(t, tc.expected, response)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestNewIngredient(t *testing.T) {
	db := configurations.WelshDatabase()
	server := configurations.WelshServer(db)
	defer configurations.CloseDatabase(db)

	tcs := []struct {
		name     string
		status   int
		username string
		request  recipes.NewRecipeRequest
		expected recipes.Recipe
		mistake  mistake.Mistake
	}{
		{
			name:     "should create an ingredient (cheddar lover)",
			status:   http.StatusCreated,
			username: constants.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Guacamole",
			},
			expected: recipes.Recipe{
				Name:      "Guacamole",
				CreatedBy: constants.CheddarLoverUser.ID,
			},
		},
		{
			name:     "should create an ingredient (admin)",
			status:   http.StatusCreated,
			username: constants.AdminUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Guacamole",
			},
			expected: recipes.Recipe{
				Name:      "Guacamole",
				CreatedBy: constants.AdminUser.ID,
			},
		},
		{
			name:     "should create a none gluten free ingredient (default)",
			status:   http.StatusCreated,
			username: constants.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Guacamole",
			},
			expected: recipes.Recipe{
				Name:      "Guacamole",
				CreatedBy: constants.CheddarLoverUser.ID,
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
			username: constants.BasicUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a bad request mistake (invalid name)",
			status:   http.StatusBadRequest,
			username: constants.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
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
			body, err := json.Marshal(tc.request)
			assert.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/recipes", bytes.NewBuffer(body))
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusCreated {
				var response recipes.RecipeResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				assert.NoError(t, err)
				assertIngredientResponse(t, tc.expected, response)

				var ingredient recipes.Recipe
				result := db.First(&ingredient, response.ID)
				assert.NoError(t, result.Error)
				assertIngredient(t, tc.expected, ingredient)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestDeleteIngredient(t *testing.T) {
	db := configurations.WelshDatabase()
	server := configurations.WelshServer(db)
	defer configurations.CloseDatabase(db)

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
			username: constants.CheddarLoverUser.Username,
			id:       constants.CheddarIngredient.ID.String(),
		},
		{
			name:     "should delete an ingredient (admin)",
			status:   http.StatusCreated,
			username: constants.AdminUser.Username,
			id:       constants.BreadBunIngredient.ID.String(),
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
			id:      constants.CheddarIngredient.ID.String(),
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       constants.CheddarIngredient.ID.String(),
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: constants.BasicUser.Username,
			id:       constants.CheddarIngredient.ID.String(),
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a not found mistake",
			status:   http.StatusNotFound,
			username: constants.CheddarLoverUser.Username,
			id:       uuid.NewString(),
			mistake:  *mistake.New(http.StatusNotFound),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := fmt.Sprintf("/recipes/%s", tc.id)
			req, err := http.NewRequest(http.MethodPost, endpoint, nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func assertIngredient(t *testing.T, expected, actual recipes.Recipe) {
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.Description, actual.Description)
	assert.Equal(t, expected.CreatedBy, actual.CreatedBy)
}

func assertIngredientResponse(t *testing.T, expected recipes.Recipe, actual recipes.RecipeResponse) {
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.Description, actual.Description)
	assert.Equal(t, expected.CreatedBy, actual.CreatedBy)
}
