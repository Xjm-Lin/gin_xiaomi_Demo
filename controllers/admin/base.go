package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseController struct{}

// 提示成功信息,message:提示信息,redirectUrl:跳转的URL
func (con BaseController) Success(c *gin.Context, message string, redirectUrl string) {
	//渲染提示成功的页面
	c.HTML(http.StatusOK, "admin/public/success.html", gin.H{
		"message":     message,
		"redirectUrl": redirectUrl,
	})
}

// 提示失败信息
func (con BaseController) Error(c *gin.Context, message string, redirectUrl string) {
	//渲染提示成功的页面
	c.HTML(http.StatusOK, "admin/public/error.html", gin.H{
		"message":     message,
		"redirectUrl": redirectUrl,
	})
}
