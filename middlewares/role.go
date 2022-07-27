package middlewares

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
	"golang.org/x/exp/slices"
	"net/http"
)

func RoleMiddleware(itself bool, allowed ...users.Role) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authenticated := utils.ContextGetT[users.User](ctx, constants.CtxUser)

		if authenticated == nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
			return
		}

		if itself {
			var user users.User
			err := ctx.ShouldBindUri(&user)

			if err == nil && user.ID == authenticated.ID {
				return
			}
		}

		if !slices.Contains(allowed, authenticated.Role) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, mistake.New(http.StatusForbidden))
			return
		}
	}
}
