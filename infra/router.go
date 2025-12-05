package infra

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/config"
	"git.hblab.vn/hblab/blockchain/base-api-go/controller"
	"git.hblab.vn/hblab/blockchain/base-api-go/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "git.hblab.vn/hblab/blockchain/base-api-go/docs"
)

type Server struct {
	Router *gin.Engine
	Store  neo4j.DriverWithContext
}

func SetupServer(s neo4j.DriverWithContext) Server {
	// Init router
	r := gin.New()

	// Global middleware
	// Logger middleware will write the logs to gin.DefaultWriter even if you set with GIN_MODE=release.
	// By default, gin.DefaultWriter = os.Stdout
	r.Use(gin.Logger())

	// Recovery middleware recovers from any panics and writes a 500 if there was one.
	r.Use(gin.Recovery())

	// Custom middleware
	r.Use(middleware.HandleError)
	r.NoRoute(middleware.HandleNoRoute)
	r.NoMethod(middleware.HandleNoMethod)

	database := os.Getenv("NEO4J_DATABASE")
	userCtrl := controller.NewUserController(s, database)

	// Config route
	v1 := r.Group("api/v1/")
	{
		// CORS config
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"*"},
			AllowMethods:     []string{"POST", "GET", "PATCH", "PUT", "DELETE"},
			AllowHeaders:     []string{"Access-Control-Allow-Headers", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: true,
			MaxAge:           24 * time.Hour,
		}))

		v1.POST("/login", userCtrl.Login)
		v1.POST("/refresh_token", userCtrl.RefreshToken)

		users := v1.Group("/user")
		{
			users.Use(middleware.JwtAuth(s)).GET("/profile", userCtrl.GetUser)
			users.Use(middleware.JwtAuth(s)).PUT("/profile", userCtrl.UpdateUser)
			users.Use(middleware.JwtAuth(s)).POST("/logout", userCtrl.Logout)
		}
	}

	// health check
	r.GET("api/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	if config.IsDevelopment() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	return Server{
		Store:  s,
		Router: r,
	}
}
