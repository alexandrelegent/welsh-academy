package recipes_test

import (
	"testing"

	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/utils"
)

func TestIsGlutenFree(t *testing.T) {
	tcs := []struct {
		name     string
		recipe   recipes.Recipe
		expected bool
	}{
		{
			name: "should be gluten free",
			recipe: recipes.Recipe{
				Ingredients: []ingredients.Ingredient{
					{IsGlutenFree: true},
					{IsGlutenFree: true},
				},
			},
			expected: true,
		},
		{
			name: "should not be gluten free",
			recipe: recipes.Recipe{
				Ingredients: []ingredients.Ingredient{
					{IsGlutenFree: false},
					{IsGlutenFree: false},
				},
			},
			expected: false,
		},
		{
			name: "should not be gluten free with at least one not gluten free",
			recipe: recipes.Recipe{
				Ingredients: []ingredients.Ingredient{
					{IsGlutenFree: true},
					{IsGlutenFree: true},
					{IsGlutenFree: true},
					{IsGlutenFree: false},
				},
			},
			expected: false,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
            utils.AssertEq(t, tc.expected, tc.recipe.IsGlutenFree())
		})
	}
}
