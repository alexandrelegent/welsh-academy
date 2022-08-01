package recipes_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/tests"
	"gitlab.com/alegent/welsh-academy/utils"
)

// todo do the actual tests
// todo dont forget star and unstar

func TestGetRecipes(t *testing.T) {
	tcs := []struct {
		name     string
		queries  map[string]string
		expected []recipes.Recipe
	}{
		{
			name: "should retrieve recipes lists",
			expected: []recipes.Recipe{
				tests.CheeseBurgerRecipe, tests.SteakFriesRecipe,
			},
		},
		{
			name: "should retrieve a smaller page of recipes",
			queries: map[string]string{
				"length": "1",
			},
			expected: []recipes.Recipe{
				tests.CheeseBurgerRecipe,
			},
		},
		{
			name: "should retrieve a different offset page of recipes",
			queries: map[string]string{
				"length": "1",
				"offset": "2",
			},
			expected: []recipes.Recipe{
				tests.SteakFriesRecipe,
			},
		},
		{
			name: "should return a filtered list of recipes",
			queries: map[string]string{
				"s": "ched",
			},
			expected: []recipes.Recipe{
				tests.CheeseBurgerRecipe,
			},
		},
		// todo maybe also search for ingredient in the recipes
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			req, err := http.NewRequest(http.MethodGet, "/recipes", nil)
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

			var responses []recipes.RecipeResponse
			err = json.Unmarshal(res.Body.Bytes(), &responses)
			assert.NoError(t, err)
			assert.Equal(t, len(tc.expected), len(responses))

			for _, expected := range tc.expected {
				actual := utils.First(responses, func(recipe *recipes.RecipeResponse) bool {
					return expected.ID == recipe.ID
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
		expected recipes.Recipe
		mistake  mistake.Mistake
	}{
		{
			name:     "should retrieve an recipe",
			status:   http.StatusOK,
			id:       tests.SteakFriesRecipe.ID,
			expected: tests.SteakFriesRecipe,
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
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestNewIngredient(t *testing.T) {
	tcs := []struct {
		name     string
		status   int
		username string
		request  recipes.NewRecipeRequest
		expected recipes.Recipe
		mistake  mistake.Mistake
	}{
		{
			name:     "should create a new recipe (cheddar lover)",
			status:   http.StatusCreated,
			username: tests.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Cheddar + Fries",
				Ingredients: []string{
					tests.FriesIngredient.ID,
					tests.CheddarIngredient.ID,
				},
			},
			expected: recipes.Recipe{
				Name:      "Cheddar + Fries",
				CreatedBy: tests.CheddarLoverUser.ID,
				Ingredients: []ingredients.Ingredient{
					tests.FriesIngredient,
					tests.CheddarIngredient,
				},
			},
		},
		{
			name:     "should create a recipes (admin)",
			status:   http.StatusCreated,
			username: tests.AdminUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Just BreadBun ???",
				Ingredients: []string{
					tests.BreadBunIngredient.ID,
				},
			},
			expected: recipes.Recipe{
				Name:      "Just BreadBun ???",
				CreatedBy: tests.AdminUser.ID,
				Ingredients: []ingredients.Ingredient{
					tests.BreadBunIngredient,
				},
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
			request: recipes.NewRecipeRequest{
				Name: "",
				Ingredients: []string{
					tests.FriesIngredient.ID,
				},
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
		{
			name:     "should return a bad request mistake (empty list of ingredients)",
			status:   http.StatusBadRequest,
			username: tests.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
				Name:        "Empty",
				Ingredients: []string{},
			},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_INGREDIENTS",
				Description: "'ingredients' cannot be empty or invalid",
				Field: func() *string {
					field := "ingredients"
					return &field
				}(),
			}),
		},
		{
			name:     "should return a bad request mistake (ingredients does not exists)",
			status:   http.StatusBadRequest,
			username: tests.CheddarLoverUser.Username,
			request: recipes.NewRecipeRequest{
				Name: "Invalid",
				Ingredients: []string{
					uuid.NewString(),
				},
			},
			mistake: *mistake.New(http.StatusBadRequest, mistake.MistakeDetail{
				Error:       "INVALID_INGREDIENTS",
				Description: "'ingredients' cannot be empty or invalid",
				Field: func() *string {
					field := "ingredients"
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
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestUpdateRecipe(t *testing.T) {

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
			name:     "should delete a recipe (cheddar lover)",
			status:   http.StatusNoContent,
			username: tests.CheddarLoverUser.Username,
			id:       tests.SteakFriesRecipe.ID,
		},
		{
			name:     "should delete a recipe (admin)",
			status:   http.StatusCreated,
			username: tests.AdminUser.Username,
			id:       tests.CheeseBurgerRecipe.ID,
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
			id:      tests.SteakFriesRecipe.ID,
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
			id:       tests.SteakFriesRecipe.ID,
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: tests.BasicUser.Username,
			id:       tests.SteakFriesRecipe.ID,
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

			endpoint := fmt.Sprintf("/recipes/%s", tc.id)
			req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				var recipe recipes.Recipe
				result := db.Where(recipes.Recipe{ID: tc.id}).First(&recipe)
				assert.True(t, errors.Is(result.Error, gorm.ErrRecordNotFound))

				exist := db.Unscoped().Where(recipes.Recipe{ID: tc.id}).First(&recipe)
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

func TestStarRecipe(t *testing.T) {
	tcs := []struct {
		name     string
		id       string
		status   int
		username string
		mistake  mistake.Mistake
	}{}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			db := configurations.WelshDatabase()
			server := configurations.WelshServer(db)
			defer configurations.CloseDatabase(db)

			endpoint := fmt.Sprintf("/recipes/%s/star", tc.id)
			req, err := http.NewRequest(http.MethodPut, endpoint, nil)
			assert.NoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			assert.Equal(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				var user users.User
				db := db.Where(users.User{Username: tc.username}).First(&user)
				assert.NoError(t, db.Error)

				//recipe := utils.First(user.StarRecipes, func(recipe *recipes.Recipe) bool {
				//	return recipe.ID == tc.id
				//})

				//assert.NotNil(t, recipe)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			assert.NoError(t, err)
			tests.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestUnstarRecipe(t *testing.T) {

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
