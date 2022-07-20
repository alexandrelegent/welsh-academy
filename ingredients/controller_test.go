package ingredients_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/ingredients"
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
		expected []ingredients.IngredientResponse
	}{
		{
			name: "should retrieve ingredients lists",
		},
		{
			name: "should retrieve a smaller page of ingredients",
			queries: map[string]string{
				"length": "1",
			},
		},
		{
			name: "should retrieve a different offset page of ingredients",
			queries: map[string]string{
				"length": "1",
				"offset": "2",
			},
		},
		{
			name: "should return a filtered list of ingredients",
            queries: map[string]string{
                "s": "ched",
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

			var response ingredients.Ingredient
			err = json.Unmarshal(res.Body.Bytes(), &response)
			utils.AssertNoError(t, err)

		})
	}
}
