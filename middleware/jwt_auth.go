package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/apierrors"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/jwt"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/response"
)

func JwtAuth(db neo4j.DriverWithContext) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		err := jwt.TokenValid(ctx, db)
		if err != nil {
			err = apierrors.NewErrorf(apierrors.Unauthorized, "Unauthorized")
			response.Error(ctx, err)
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
