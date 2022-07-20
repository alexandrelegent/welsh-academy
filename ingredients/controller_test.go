package ingredients_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/utils"
)

func TestGetIngredients(t *testing.T) {
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

	tcs := []struct {
		name     string
		queries  map[string]string
		expected []ingredients.Ingredient
	}{
		{
			name: "should retrieve ingredients lists",
			expected: []ingredients.Ingredient{
				configurations.BreadBunIngredient,
				configurations.CheddarIngredient,
			},
		},
		{
			name: "should retrieve a smaller page of ingredients",
			queries: map[string]string{
				"length": "1",
			},
			expected: []ingredients.Ingredient{
				configurations.BreadBunIngredient,
			},
		},
		{
			name: "should retrieve a different offset page of ingredients",
			queries: map[string]string{
				"length": "1",
				"offset": "2",
			},
			expected: []ingredients.Ingredient{
				configurations.CheddarIngredient,
			},
		},
		{
			name: "should return a filtered list of ingredients",
			queries: map[string]string{
				"s": "ched",
			},
			expected: []ingredients.Ingredient{
				configurations.CheddarIngredient,
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, "/ingredients", nil)
			utils.AssertNoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, http.StatusOK, status)

			var responses []ingredients.IngredientResponse
			err = json.Unmarshal(res.Body.Bytes(), &responses)
			utils.AssertNoError(t, err)

			for _, expected := range tc.expected {
				actual := utils.First(responses, func(ingredient ingredients.IngredientResponse) bool {
					return expected.ID == ingredient.ID
				})

				assertIngredientResponse(t, expected, *actual)
			}
		})
	}
}

func TestGetIngredient(t *testing.T) {
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			id:       configurations.BreadBunIngredient.ID.String(),
			expected: configurations.BreadBunIngredient,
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
			endpoint := fmt.Sprintf("/ingredients/%s", tc.id)
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			utils.AssertNoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusOK {
				var response ingredients.IngredientResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				assertIngredientResponse(t, tc.expected, response)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			utils.AssertNoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestNewIngredient(t *testing.T) {
	server := configurations.WelshServer()
	db := configurations.WelshDatabase()
	sqlitedb, _ := db.DB()
	defer sqlitedb.Close()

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
			username: configurations.CheddarLoverUser.Username,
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
				CreatedBy:    configurations.CheddarLoverUser.ID,
			},
		},
		{
			name:     "should create an ingredient (admin)",
			status:   http.StatusCreated,
			username: configurations.AdminUser.Username,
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
				CreatedBy:    configurations.AdminUser.ID,
			},
		},
		{
			name:     "should create a none gluten free ingredient (default)",
			status:   http.StatusCreated,
			username: configurations.CheddarLoverUser.Username,
			request: ingredients.NewIngredientRequest{
				Name: "Guacamole",
			},
			expected: ingredients.Ingredient{
				Name:         "Guacamole",
				IsGlutenFree: false,
				CreatedBy:    configurations.CheddarLoverUser.ID,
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
			username: configurations.BasicUser.Username,
			mistake:  *mistake.New(http.StatusForbidden),
		},
		{
			name:     "should return a bad request mistake (invalid name)",
			status:   http.StatusBadRequest,
			username: configurations.CheddarLoverUser.Username,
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
			body, err := json.Marshal(tc.request)
			utils.AssertNoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/ingredients", bytes.NewBuffer(body))
			utils.AssertNoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusCreated {
				var response ingredients.IngredientResponse
				err = json.Unmarshal(res.Body.Bytes(), &response)
				utils.AssertNoError(t, err)
				assertIngredientResponse(t, tc.expected, response)

				var ingredient ingredients.Ingredient
				result := db.First(&ingredient, response.ID)
				utils.AssertNoError(t, result.Error)
				assertIngredient(t, tc.expected, ingredient)
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			utils.AssertNoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func TestDeleteIngredient(t *testing.T) {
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
			name:     "should delete an ingredient (cheddar lover)",
			status:   http.StatusNoContent,
			username: configurations.CheddarLoverUser.Username,
            id: configurations.CheddarIngredient.ID.String(),
		},
		{
			name:     "should delete an ingredient (admin)",
			status:   http.StatusCreated,
			username: configurations.AdminUser.Username,
            id: configurations.BreadBunIngredient.ID.String(),
		},
		{
			name:    "should return an unauthorized mistake",
			status:  http.StatusUnauthorized,
            id: configurations.CheddarIngredient.ID.String(),
			mistake: *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return an unauthorized mistake (bad auth)",
			status:   http.StatusUnauthorized,
			username: "some_unknown",
            id: configurations.CheddarIngredient.ID.String(),
			mistake:  *mistake.New(http.StatusUnauthorized),
		},
		{
			name:     "should return a forbidden mistake (basic user)",
			status:   http.StatusForbidden,
			username: configurations.BasicUser.Username,
            id: configurations.CheddarIngredient.ID.String(),
			mistake:  *mistake.New(http.StatusForbidden),
		},
        {
            name: "should return a not found mistake",
            status: http.StatusNotFound,
            username: configurations.CheddarLoverUser.Username,
            id: uuid.NewString(),
            mistake: *mistake.New(http.StatusNotFound),
        },
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
            endpoint := fmt.Sprintf("/ingredients/%s", tc.id)
			req, err := http.NewRequest(http.MethodPost, endpoint, nil)
			utils.AssertNoError(t, err)

			res := httptest.NewRecorder()
			server.ServeHTTP(res, req)

			status := res.Result().StatusCode
			utils.AssertEq(t, tc.status, status)

			if tc.status == http.StatusNoContent {
				return
			}

			var response mistake.Mistake
			err = json.Unmarshal(res.Body.Bytes(), &response)
			utils.AssertNoError(t, err)
			mistake.AssertMistake(t, tc.mistake, response)
		})
	}
}

func assertIngredient(t *testing.T, expected, actual ingredients.Ingredient) {
	utils.AssertEq(t, expected.Name, actual.Name)
	utils.AssertEq(t, expected.IsGlutenFree, actual.IsGlutenFree)
	utils.AssertEq(t, expected.CreatedBy, actual.CreatedBy)
}

func assertIngredientResponse(t *testing.T, expected ingredients.Ingredient, actual ingredients.IngredientResponse) {
	utils.AssertEq(t, expected.Name, actual.Name)
	utils.AssertEq(t, expected.IsGlutenFree, actual.IsGlutenFree)
	utils.AssertEq(t, expected.CreatedBy, actual.CreatedBy)
}
