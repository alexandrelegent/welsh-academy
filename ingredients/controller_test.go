package ingredients_test

import (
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
			utils.AssertEq(t, http.StatusOK, status)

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

func assertIngredientResponse(t *testing.T, expected ingredients.Ingredient, actual ingredients.IngredientResponse) {
	utils.AssertEq(t, expected.Name, actual.Name)
	utils.AssertEq(t, expected.IsGlutenFree, actual.IsGlutenFree)
	utils.AssertEq(t, expected.IsGlutenFree, actual.IsGlutenFree)
	utils.AssertEq(t, expected.CreatedBy, actual.CreatedBy)
}
