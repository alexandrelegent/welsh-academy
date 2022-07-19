package mistake

import (
	"log"
	"net/http"
	"testing"

	"gitlab.com/alegent/welsh-academy/utils"
)

type Mistake struct {
	Error       MistakeError    `json:"error"`
	Description string          `json:"description"`
	Details     []MistakeDetail `json:"details"`
}

type MistakeDetail struct {
	Error       string  `json:"error"`
	Description string  `json:"description"`
	Field       *string `json:"field"`
}

type MistakeError string

const (
	BadRequest          MistakeError = "BAD_REQUEST"
	Unauthorized        MistakeError = "UNAUTHORIZED"
	Forbidden           MistakeError = "FORBIDDEN"
	NotFound            MistakeError = "NOT_FOUND"
	InternalServerError MistakeError = "INTERNAL_SERVER_ERROR"
)

func New(status int, details ...MistakeDetail) (mistake *Mistake) {
	if details == nil {
		details = []MistakeDetail{}
	}

	switch status {
	case http.StatusBadRequest:
		mistake = &Mistake{
			Error:       BadRequest,
			Description: "Request data is invalid",
			Details:     details,
		}
	case http.StatusUnauthorized:
		mistake = &Mistake{
			Error:       Unauthorized,
			Description: "Resource required an authorized user",
			Details:     details,
		}
	case http.StatusForbidden:
		mistake = &Mistake{
			Error:       Forbidden,
			Description: "Resource is forbidden",
			Details:     details,
		}
	case http.StatusNotFound:
		mistake = &Mistake{
			Error:       NotFound,
			Description: "Resource does not exists",
			Details:     details,
		}
	case http.StatusInternalServerError:
		mistake = &Mistake{
			Error:       InternalServerError,
			Description: "Internal Server Error",
			Details:     details,
		}
	default:
		log.Fatalln("mistake is not defined for this status code")
	}

	return mistake
}

// This is a test function, that probably shouldn't be here
// However, I have some trouble to import it when it was in the package `mistake_test`,
// but I don't want to lost a lot of time on this, so here we are.
// todo find the correct detail to test (because details can be out of order)
func AssertMistake(t *testing.T, expected, actual Mistake) {
	utils.AssertEq(t, &expected.Error, &actual.Error)
	utils.AssertEq(t, &expected.Description, &actual.Description)
	utils.AssertEq(t, len(expected.Details), len(actual.Details))

	for i := range expected.Details {
		utils.AssertEq(t, &expected.Details[i].Error, &actual.Details[i].Error)
		utils.AssertEq(t, &expected.Details[i].Description, &actual.Details[i].Description)
		utils.AssertEq(t, &expected.Details[i].Field, &actual.Details[i].Field)
	}
}
