package middlewares

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"strconv"
)

type Page struct {
	Length int
	Offset int
}

func PageBind(ctx *gin.Context) {
	length, _ := strconv.Atoi(ctx.Query("length"))
	offset, _ := strconv.Atoi(ctx.Query("offset"))

	if length <= 0 {
		length = 10
	}

	if offset < 1 {
		offset = 1
	}

	ctx.Set(constants.CtxPageBind, Page{
		Length: length,
		Offset: offset - 1,
	})
}
