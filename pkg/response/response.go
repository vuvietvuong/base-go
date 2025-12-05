package response

import (
	"net/http"

	"git.hblab.vn/hblab/blockchain/base-api-go/domain"

	"github.com/gin-gonic/gin"
)

func OK(ctx *gin.Context, data interface{}) {
	response(ctx, http.StatusOK, data)
}

func WithStatusCode(ctx *gin.Context, code int, data interface{}) {
	response(ctx, code, data)
}

func response(ctx *gin.Context, code int, data interface{}) {
	ctx.JSON(code, domain.Response{
		Meta: domain.MetaType{
			Code:    code,
			Message: http.StatusText(code),
		},
		Data: data,
	})
}
