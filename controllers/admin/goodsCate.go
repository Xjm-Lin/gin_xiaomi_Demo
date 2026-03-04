package admin

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GoodsCateController struct {
	BaseController
}

// 显示首页的函数
func (con GoodsCateController) Index(c *gin.Context) {
	//获取商品分类数据
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=0").Preload("GoodsCateItems").Find(&goodsCateList)

	c.HTML(http.StatusOK, "admin/goodsCate/index.html", gin.H{
		"goodsCateList": goodsCateList,
	})
}

// 显示商品分类
func (con GoodsCateController) Add(c *gin.Context) {
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=?", 0).Find(&goodsCateList)

	c.HTML(200, "admin/goodsCate/add.html", gin.H{
		"goodsCateList": goodsCateList,
	})
}

// 执行添加商品分类操作
func (con GoodsCateController) DoAdd(c *gin.Context) {
	//获取表单数据
	title := c.PostForm("title")
	pid, err1 := models.Int(c.PostForm("pid"))
	link := c.PostForm("link")
	template := c.PostForm("template")
	subTitle := c.PostForm("sub_title")
	keywords := c.PostForm("keywords")
	description := c.PostForm("description")
	sort, err2 := models.Int(c.PostForm("sort"))
	status, err3 := models.Int(c.PostForm("status"))

	if err1 != nil || err3 != nil {
		con.Error(c, "传入参数的类型错误", "/admin/goodsCate/add")
		return
	}
	if err2 != nil {
		con.Error(c, "传入的排序值错误", "/admin/goodsCate/add")
		return
	}

	//保存传入的图片
	cateImgDir, _ := models.UplodImg(c, "cate_img")
	goodsCate := models.GoodsCate{
		Title:       title,
		Pid:         pid,
		Link:        link,
		Template:    template,
		SubTitle:    subTitle,
		CateImg:     cateImgDir,
		Keywords:    keywords,
		Description: description,
		Sort:        sort,
		Status:      status,
		AddTime:     int(models.GetUnix()),
	}
	//再数据库表中新增数据
	err4 := models.DB.Create(&goodsCate).Error
	if err4 != nil {
		con.Error(c, "新增数据失败", "/admin/goodsCate/add")
		return
	}
	con.Success(c, "新增数据成功", "/admin/goodsCate/add")

}

// 修改商品分类
func (con GoodsCateController) Edit(c *gin.Context) {

	//获取要修改的数据id
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入的参数错误", "/admin/goodsCate/edit")
		return
	}
	//使用id查找要修改的数据
	goodsCate := models.GoodsCate{Id: id}
	models.DB.Find(&goodsCate)

	//获取顶级菜单
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=?", 0).Find(&goodsCateList)

	c.HTML(200, "admin/goodsCate/edit.html", gin.H{
		"goodsCate":     goodsCate,
		"goodsCateList": goodsCateList,
	})
}

// 执行修改商品分类操作
func (con GoodsCateController) DoEdit(c *gin.Context) {
	//获取表单数据
	id, err4 := models.Int(c.PostForm("id"))
	title := c.PostForm("title")
	pid, err1 := models.Int(c.PostForm("pid"))
	link := c.PostForm("link")
	template := c.PostForm("template")
	subTitle := c.PostForm("sub_title")
	keywords := c.PostForm("keywords")
	description := c.PostForm("description")
	sort, err2 := models.Int(c.PostForm("sort"))
	status, err3 := models.Int(c.PostForm("status"))

	if err1 != nil || err3 != nil || err4 != nil {
		con.Error(c, "传入参数的类型错误", "/admin/goodsCate/add")
		return
	}
	if err2 != nil {
		con.Error(c, "传入的排序值错误", "/admin/goodsCate/add")
		return
	}
	//如果没有长传图片的话，图片不需要进行修改
	cateImgDir, _ := models.UplodImg(c, "cate_img")

	goodsCate := models.GoodsCate{Id: id}
	models.DB.Find(&goodsCate)
	goodsCate.Title = title
	goodsCate.Pid = pid
	goodsCate.Link = link
	goodsCate.Template = template
	goodsCate.SubTitle = subTitle
	goodsCate.Keywords = keywords
	goodsCate.Description = description
	goodsCate.Sort = sort
	goodsCate.Status = status

	//判断图片是否需要修改
	if cateImgDir != "" {
		//保存传入的图片
		goodsCate.CateImg = cateImgDir
	}

	//将数据保存到数据库，并监听error
	err5 := models.DB.Save(&goodsCate).Error
	if err5 != nil {
		con.Error(c, "修改数据失败", "/admin/goodsCate/edit?id="+models.String(goodsCate.Id))
		return
	}
	con.Success(c, "数据修改成功", "/admin/goodsCate")
}

// 删除商品分类
func (con GoodsCateController) Delete(c *gin.Context) {
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/goodsCate")
	} else {
		//根据ID获取数据
		goodsCate := models.GoodsCate{Id: id}
		models.DB.Find(&goodsCate)

		//分类进行判断，如果是顶级分类的话，下面还有子分类的话，则不让删除
		if goodsCate.Pid == 0 {
			goodsCateList := []models.GoodsCate{} //获取所有的分类数据
			models.DB.Where("pid=?", goodsCate.Id).Find(&goodsCateList)
			if len(goodsCateList) > 0 {
				con.Error(c, "该分类下面还有子分类，不允许删除", "/admin/goodsCate")
				return
			} else {
				models.DB.Delete(&goodsCate)
				con.Success(c, "删除修改成功", "/admin/goodsCate")
				return
			}

		} else {
			models.DB.Delete(&goodsCate)
			con.Success(c, "删除修改成功", "/admin/goodsCate")
		}
	}

}
