package middlewares

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
	"golang.org/x/exp/slices"
	"net/http"
)

func RoleMiddleware(itself bool, allowed ...users.Role) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		u, exist := ctx.Get(CtxUser)

		if !exist {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
			return
		}

		authenticatedUser := u.(users.User)

		if itself {
			var uriUser users.User

			if err := ctx.ShouldBindUri(&uriUser); err != nil {
				// todo: response
				return
			}

			if uriUser.ID == authenticatedUser.ID {
				return
			}
		}

		if !slices.Contains(allowed, authenticatedUser.Role) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, mistake.New(http.StatusForbidden))
			return
		}
	}
}
