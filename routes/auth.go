package routes

import (
	"go-auth/controllers"
	"go-auth/middlewares"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine) {
	r.POST("/login", controllers.Login)
	r.POST("/signup", controllers.Signup)

	r.Use(middlewares.IsAuthorised())
	{
		r.GET("/home", controllers.Home)
		r.GET("/premium", controllers.Premium)
	}

	r.GET("/logout", controllers.Logout)
}
