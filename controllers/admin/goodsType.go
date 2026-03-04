package admin

import (
	"ginshop02/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type GoodsTypeController struct {
	BaseController
}

// 商品类型管理
func (con GoodsTypeController) Index(c *gin.Context) {
	goodsList := []models.GoodsType{} //创建结构体的切片
	models.DB.Find(&goodsList)        //在数据库中进行查找
	//返回到前台页面
	c.HTML(http.StatusOK, "admin/goodsType/index.html", gin.H{
		"goodsList": goodsList,
	})
}

func (con GoodsTypeController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/goodsType/add.html", gin.H{})
}

// 执行添加商品类型
func (con GoodsTypeController) DoAdd(c *gin.Context) {
	//获取前端页面的数据，Trim是去除空格
	title := strings.Trim(c.PostForm("title"), " ")
	description := strings.Trim(c.PostForm("description"), " ")
	status, err1 := models.Int(c.PostForm("status"))
	if err1 != nil {
		con.Error(c, "传入的参数错误", "/admin/goodsType/add")
		return
	}
	if title == "" {
		con.Error(c, "标题不能为空", "/admin/goodsType/add")
		return
	}
	//获得GoodsType对应的结构体并进行赋值
	goodsType := models.GoodsType{
		Title:       title,                 //标题
		Description: description,           //描述
		Status:      status,                //状态
		AddTime:     int(models.GetUnix()), //系统当前日期的时间戳
	}

	//写入到数据库中
	err := models.DB.Create(&goodsType).Error
	if err != nil {
		con.Error(c, "增加商品类型失败", "/admin/goodsType/add")
	} else {
		con.Success(c, "增加商品类型成功", "/admin/goodsType")
	}

}

func (con GoodsTypeController) Edit(c *gin.Context) {
	id, err := models.Int(c.Query("id")) //获取url中的id

	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/goodsType")
	} else {
		goodsType := models.GoodsType{Id: id}
		models.DB.Find(&goodsType)

		//把数据传到前端
		c.HTML(http.StatusOK, "admin/goodsType/edit.html", gin.H{
			"goodsType": goodsType,
		})
	}

}
func (con GoodsTypeController) DoEdit(c *gin.Context) {
	//执行修改商品类型
	id, err := models.Int(c.PostForm("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/goodsType")
		return
	}
	//通过PostForm获取前端页面POST的数据
	title := strings.Trim(c.PostForm("title"), " ")
	description := strings.Trim(c.PostForm("description"), " ")
	status, err1 := models.Int(c.PostForm("status"))
	if err1 != nil {
		con.Error(c, "数据传输错误", "/admin/goodsType/edit?id="+models.String(id))
		return
	}

	if title == "" {
		con.Error(c, "标题不能为空", "/admin/goodsType/edit?id="+models.String(id))
		return
	}

	goodsType := models.GoodsType{Id: id}
	models.DB.Find(&goodsType)
	goodsType.Title = title             //直接对对应的值进行修改
	goodsType.Description = description //直接对对应的值进行修改
	goodsType.Status = status           //直接对对应的值进行修改

	if err := models.DB.Save(&goodsType).Error; err != nil {
		con.Error(c, "修改失败", "/admin/goodsType/edit?id="+models.String(id))
	} else {
		con.Success(c, "修改成功", "/admin/goodsType")
	}

}

func (con GoodsTypeController) Delete(c *gin.Context) {
	//执行删除商品类型
	c.HTML(http.StatusOK, "admin/goodsType/index.html", gin.H{})
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入数据错误", "/admin/goodsType")
	}
	goodsType := models.GoodsType{}

	if err := models.DB.Where("id=?", id).Delete(&goodsType).Error; err != nil {
		con.Error(c, "删除数据失败", "/admin/goodsType")
	} else {
		con.Success(c, "删除数据成功", "/admin/goodsType")
	}

}
