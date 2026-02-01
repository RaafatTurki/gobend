package user

import (
	"github.com/gin-gonic/gin"

	. "gobend/utils"
)

func Router(router *gin.RouterGroup) *gin.RouterGroup {
	group := router.Group("/user")

	group.GET("", func(c *gin.Context) {
		JsonData(c.Writer, gin.H{
			"id":       1,
			"username": "potato",
		})
	})

	group.GET("/list", func(c *gin.Context) {
		JsonData(c.Writer, gin.H{
			"id":       2,
			"username": "potato",
		})
	})

	return group
}
