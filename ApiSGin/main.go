package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type user struct {
	UserName string `json:"username"`
	Gender   string `json:"gender"`
}

func setupRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, "pong")
	})

	return router
}

func PostUser(router *gin.Engine) *gin.Engine {
	router.POST("/user", func(c *gin.Context) {
		var user user
		c.BindJSON(&user)
		c.JSON(http.StatusOK, user)
	})
	return router
}

func main() {

	router := setupRouter()
	router = PostUser(router)
	router.Run(":8080")
}
