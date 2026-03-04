package admin

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SettingController struct {
	BaseController
}

func (con SettingController) Index(c *gin.Context) {
	setting := models.Setting{}
	models.DB.Find(&setting)

	c.HTML(http.StatusOK, "admin/setting/index.html", gin.H{
		"setting": setting,
	})

}

// 执行修改的操作
func (con SettingController) DoEdit(c *gin.Context) {
	setting := models.Setting{Id: 1}
	models.DB.Find(&setting)

	//将获取到的数据绑定到结构体中
	//使用ShouldBind的方式可以进行批量绑定数据到结构体
	if err := c.ShouldBind(&setting); err != nil {
		con.Error(c, "修改数据失败", "/admin/setting")
		return
	} else {
		//ShouldBind的方式不会上传图片，所以需要手动上传
		siteLogo, err1 := models.UplodImg(c, "site_logo")
		if len(siteLogo) > 0 && err1 == nil {
			setting.SiteLogo = siteLogo
		}

		noPicture, err2 := models.UplodImg(c, "no_picture")
		if len(noPicture) > 0 && err2 == nil {
			setting.NoPicture = noPicture
		}

		err3 := models.DB.Save(&setting).Error
		if err3 != nil {
			con.Error(c, "修改数据失败", "/admin/setting")
			return
		} else {
			con.Success(c, "修改数据成功", "/admin/setting")
		}

	}
}
