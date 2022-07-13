package mistake

import (
	"log"
	"net/http"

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
	InternalServerError MistakeError = "INTERNAL_SERVER_ERROR"
)

func New(status int, details ...MistakeDetail) (mistake *Mistake) {
	switch status {
	case http.StatusBadRequest:
		mistake = &Mistake{
			Error:       BadRequest,
			Description: "Request data is invalid",
			Details:     utils.DefaultSlice(details),
		}
	case http.StatusUnauthorized:
		mistake = &Mistake{
			Error:       Unauthorized,
			Description: "Resource required an authorized user",
			Details:     utils.DefaultSlice(details),
		}
	case http.StatusForbidden:
		mistake = &Mistake{
			Error:       Forbidden,
			Description: "Resource is forbidden",
			Details:     utils.DefaultSlice(details),
		}
	case http.StatusInternalServerError:
		mistake = &Mistake{
			Error:       Forbidden,
			Description: "Internal Server Error",
			Details:     utils.DefaultSlice(details),
		}
    default:
        panic("mistake is not defined for this status code")
	}

	return mistake
}
