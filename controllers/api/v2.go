package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type V2Controller struct{}

func (con V2Controller) Index(c *gin.Context) {
}

func (con V2Controller) UserList(c *gin.Context) {
	c.String(http.StatusOK, "我是ApiController下面的UserList...")
}

func (con V2Controller) PList(c *gin.Context) {
	c.String(http.StatusOK, "我是ApiController下面的PList...")
}
