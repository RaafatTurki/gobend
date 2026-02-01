package root

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gobend/modules/user"
	. "gobend/utils"
)

func Router() http.Handler {
	router := gin.New()
	router.Use(
		ReqID(),
		ReqLogger(),
		Recovery(),
	)

	router.GET("/health", func(c *gin.Context) {
		JsonData(c.Writer, "OK")
		// JsonError(c.Writer, http.StatusOK, "XXX")
	})

	user.Router(router.Group(""))

	return router
}
