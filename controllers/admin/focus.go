package admin

import (
	"fmt"
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type FocusController struct {
	BaseController
}

// 轮播图片的管理
func (con FocusController) Index(c *gin.Context) {
	focusList := []models.Focus{}
	models.DB.Find(&focusList)
	c.HTML(http.StatusOK, "admin/focus/index.html", gin.H{
		"focusList": focusList,
	})
}

// 添加轮播图
func (con FocusController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/focus/add.html", gin.H{})
}

// 执行添加轮播图
func (con FocusController) DoAdd(c *gin.Context) {
	//1、获取前台页面传过来的表单数据
	title := c.PostForm("title")
	focusType, err1 := models.Int(c.PostForm("focus_type"))
	link := c.PostForm("link")
	sort, err2 := models.Int(c.PostForm("sort"))
	status, err3 := models.Int(c.PostForm("status"))

	if err1 != nil || err3 != nil {
		con.Error(c, "非法请求", "/admin/focus/add")
	}
	if err2 != nil {
		con.Error(c, "请输入正确的排序值", "/admin/focus/add")
	}
	//调用保存图片的函数
	focusImgSrc, err := models.UplodImg(c, "focus_img")
	if err != nil {
		fmt.Println(err)
	}
	//将获取到的数据实例化到结构体中进行保存
	focus := models.Focus{
		Title:     title,
		FocusType: focusType,
		FocusImg:  focusImgSrc,
		Link:      link,
		Sort:      sort,
		Status:    status,
		AddTime:   int(models.GetUnix()),
	}
	fmt.Println(focusImgSrc)
	//保存到数据库
	if err := models.DB.Create(&focus).Error; err != nil {
		con.Error(c, "添加轮播图失败", "/admin/focus/add")
	} else {
		con.Success(c, "添加轮播图成功", "/admin/focus")
	}

}

// 修改轮播图
func (con FocusController) Edit(c *gin.Context) {
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "传入参数错误", "/admin/focus/")
	}

	focus := models.Focus{Id: id}
	models.DB.Find(&focus)

	c.HTML(http.StatusOK, "admin/focus/edit.html", gin.H{
		"focus": focus,
	})
}

// 执行添加轮播图
func (con FocusController) DoEdit(c *gin.Context) {

	//1、获取前台页面传过来的表单数据
	id, err1 := models.Int(c.PostForm("id"))
	title := c.PostForm("title")
	focusType, err2 := models.Int(c.PostForm("focus_type"))
	link := c.PostForm("link")
	sort, err3 := models.Int(c.PostForm("sort"))
	status, err4 := models.Int(c.PostForm("status"))

	if err1 != nil || err2 != nil || err4 != nil {
		con.Error(c, "非法请求", "/admin/focus")
		return
	}
	if err3 != nil {
		con.Error(c, "请输入正确的排序值", "/admin/focus/edit?id="+models.String(id))
		return
	}
	//调用保存图片的函数
	focusImgSrc, err5 := models.UplodImg(c, "focus_img")
	if err5 != nil {
		fmt.Println(err5)
	}
	//根据id查找对应的轮播图数据
	focus := models.Focus{Id: id}
	models.DB.Find(&focus)
	//修改数据
	focus.Title = title
	focus.FocusType = focusType
	focus.Link = link
	focus.Sort = sort
	focus.Status = status
	if focusImgSrc != "" {
		focus.FocusImg = focusImgSrc
	}
	//保存数据
	err6 := models.DB.Save(&focus).Error
	if err6 != nil {
		con.Error(c, "非法请求", "/admin/focus/edit?id="+models.String(id))
		return
	} else {
		con.Success(c, "修改成功", "/admin/focus")
	}

}

// 删除轮播图
func (con FocusController) Delete(c *gin.Context) {

	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "非法请求", "/admin/focus")
		return
	}

	focus := models.Focus{Id: id}
	models.DB.Delete(&focus)
	con.Success(c, "删除成功", "/admin/focus")

}
