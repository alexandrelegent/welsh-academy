package recipes

import (
	"testing"

	"gitlab.com/alegent/welsh-academy/ingredients"
)

func TestIsGlutenFree(t *testing.T) {
	testCases := []struct {
		name     string
		recipe   Recipe
		expected bool
	}{
		{
			name: "ShouldBeGlutenFree",
			recipe: Recipe{
				Ingredients: []ingredients.Ingredient{
					{IsGlutenFree: true},
					{IsGlutenFree: true},
				},
			},
			expected: true,
		},
		{
			name: "ShouldNotBeGlutenFree",
			recipe: Recipe{
				Ingredients: []ingredients.Ingredient{
					{IsGlutenFree: false},
					{IsGlutenFree: false},
				},
			},
			expected: false,
		},
		{
			name: "ShouldNotBeGlutenFreeWithAtLeastOneNotGlutenFree",
			recipe: Recipe{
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

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			isGlutenFree := testCase.recipe.IsGlutenFree()
			if isGlutenFree != testCase.expected {
				t.Fail()
			}
		})
	}
}
