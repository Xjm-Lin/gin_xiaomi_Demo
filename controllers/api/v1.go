package api

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type V1Controller struct{}

func (con V1Controller) Index(c *gin.Context) {
	c.String(http.StatusOK, "我是ApiController下面的index...")
}

func (con V1Controller) NavList(c *gin.Context) {

	navList := []models.Nav{}
	models.DB.Find(&navList)

	c.JSON(http.StatusOK, gin.H{
		"navList": navList,
	})
}

func (con V1Controller) DoLogin(c *gin.Context) {
	c.String(http.StatusOK, "我是ApiController下面的PList...")
}
