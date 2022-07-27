package middlewares

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
	"net/http"
)

func UriBind[T any](ctx *gin.Context) {
	var bind T
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)

	if err := ctx.ShouldBindUri(&bind); err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, mistake.New(http.StatusNotFound))
		return
	}

	db = db.Where(bind).First(&bind)

	if errors.Is(db.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(http.StatusNotFound, mistake.New(http.StatusNotFound))
		return
	}

	if db.Error != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
		return
	}

	ctx.Set(constants.CtxUriBind, bind)
}
