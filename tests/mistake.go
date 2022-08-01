package tests

import (
	"github.com/stretchr/testify/assert"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/utils"
	"testing"
)

// AssertMistake
// This is a test function, that probably shouldn't be here
// However, I have some trouble to import it when it was in the package `mistake_test`,
// but I don't want to lose a lot of time on this, so here we are.
func AssertMistake(t *testing.T, expected, actual mistake.Mistake) {
	assert.Equal(t, &expected.Error, &actual.Error)
	assert.Equal(t, &expected.Description, &actual.Description)
	assert.Equal(t, len(expected.Details), len(actual.Details))

	for _, ex := range expected.Details {
		ac := utils.First(actual.Details, func(detail *mistake.MistakeDetail) bool {
			return detail.Error == ex.Error
		})

		if !assert.NotNil(t, ac) {
			continue
		}

		assert.Equal(t, ex.Error, ac.Error)
		assert.Equal(t, ex.Description, ac.Description)
		assert.Equal(t, ex.Field, ac.Field)
	}
}
