package admin

import (
	"ginshop02/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type GoodsTypeAttributeController struct {
	BaseController
}

// 商品属性管理
func (con GoodsTypeAttributeController) Index(c *gin.Context) {

	cateId, err1 := models.Int(c.Query("id")) //商品类型的id
	if err1 != nil {
		con.Error(c, "商品类型ID获取异常", "/admin/goodsTypeAttribute")
	}
	goodsTypeAttributeList := []models.GoodsTypeAttribute{}
	models.DB.Where("cate_id=?", cateId).Find(&goodsTypeAttributeList)

	//获取商品属性所属的商品类型
	goodsType := models.GoodsType{}
	models.DB.Where("id=?", cateId).Find(&goodsType)

	//返回到前台页面
	c.HTML(http.StatusOK, "admin/goodsTypeAttribute/index.html", gin.H{
		"cateId":                 cateId,
		"goodsType":              goodsType,
		"goodsTypeAttributeList": goodsTypeAttributeList,
	})
}

func (con GoodsTypeAttributeController) Add(c *gin.Context) {

	//获取当前的类型id
	cateId, err1 := models.Int(c.Query("cate_id"))
	if err1 != nil {
		con.Error(c, "cate_id获取异常", "/admin/goodsTypeAttribute/add?cate_id="+models.String(cateId))
		return
	}

	//查找所有的商品类型
	goodsTypeList := []models.GoodsType{}
	models.DB.Find(&goodsTypeList)

	c.HTML(http.StatusOK, "admin/goodsTypeAttribute/add.html", gin.H{
		"cateId":        cateId,
		"goodsTypeList": goodsTypeList,
	})
}

// 执行添加商品属性
func (con GoodsTypeAttributeController) DoAdd(c *gin.Context) {
	//获取前端页面的数据，Trim是去除空格
	title := strings.Trim(c.PostForm("title"), " ")
	cateId, err1 := models.Int(c.PostForm("cate_id"))
	attrType, err2 := models.Int(c.PostForm("attr_type"))
	attrValue := c.PostForm("attr_value")
	sort, err3 := models.Int(c.PostForm("sort"))

	if err1 != nil || err2 != nil {
		con.Error(c, "输入的参数错误", "/admin/goodsTypeAttribute/add?cate_id="+models.String(cateId))
		return
	}
	if title == "" {
		con.Error(c, "属性名称不能为空", "/admin/goodsTypeAttribute/add?cate_id="+models.String(cateId))
		return
	}
	if err3 != nil {
		con.Error(c, "排序值错误", "/admin/goodsTypeAttribute/add?cate_id="+models.String(cateId))
		return
	}
	//将修改后的数据同步到结构体中
	goodsTypeAttribute := models.GoodsTypeAttribute{
		Title:     title,
		CateId:    cateId,
		AttrType:  attrType,
		AttrValue: attrValue,
		Sort:      sort,
		Status:    1,
		AddTime:   int(models.GetUnix()),
	}

	//写入到数据库中
	err := models.DB.Create(&goodsTypeAttribute).Error

	if err != nil {
		con.Error(c, "增加商品属性失败", "/admin/goodsTypeAttribute/add?cate_id="+models.String(cateId))
	} else {
		con.Success(c, "增加商品属性成功", "/admin/goodsTypeAttribute?id="+models.String(cateId))
	}

}

// 修改商品属性
func (con GoodsTypeAttributeController) Edit(c *gin.Context) {

	//获取当前的类型id
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "cate_id获取异常", "/admin/goodsTypeAttribute/edit?cate_id="+models.String(id))
		return
	}

	//根据id查找要修改的商品类型的属性
	goodsTypeAttribute := models.GoodsTypeAttribute{}
	models.DB.Where("id=?", id).Find(&goodsTypeAttribute)

	//查找所有的商品类型
	goodsTypeList := []models.GoodsType{}
	models.DB.Find(&goodsTypeList)

	c.HTML(http.StatusOK, "admin/goodsTypeAttribute/edit.html", gin.H{
		"goodsTypeAttribute": goodsTypeAttribute,
		"goodsTypeList":      goodsTypeList,
	})
}

// 执行修改商品属性的操作
func (con GoodsTypeAttributeController) DoEdit(c *gin.Context) {
	//获取前端页面传输的数据

	//获取前端页面的数据，Trim是去除空格
	id, err1 := models.Int(c.PostForm("id"))
	title := strings.Trim(c.PostForm("title"), " ")
	cateId, err2 := models.Int(c.PostForm("cate_id"))
	attrType, err3 := models.Int(c.PostForm("attr_type"))
	attrValue := c.PostForm("attr_value")
	sort, err4 := models.Int(c.PostForm("sort"))
	//条件判断
	if err1 != nil || err2 != nil || err3 != nil {
		con.Error(c, "输入的参数错误", "/admin/goodsType/")
		return
	}
	if title == "" {
		con.Error(c, "属性名称不能为空", "/admin/goodsTypeAttribute/edit?cate_id="+models.String(id))
		return
	}
	if err4 != nil {
		con.Error(c, "排序值错误", "/admin/goodsTypeAttribute/edit?cate_id="+models.String(id))
		return
	}
	//根据id查找数据进行修改
	goodsTypeAttribute := models.GoodsTypeAttribute{}
	models.DB.Where("id=?", id).Find(&goodsTypeAttribute)

	//进行数据修改
	goodsTypeAttribute.Title = title
	goodsTypeAttribute.CateId = cateId
	goodsTypeAttribute.AttrType = attrType
	goodsTypeAttribute.AttrValue = attrValue
	goodsTypeAttribute.Sort = sort

	//将数据保存到数据库
	err5 := models.DB.Save(&goodsTypeAttribute).Error
	if err5 != nil {
		con.Error(c, "修改数据失败", "/admin/goodsTypeAttribute/edit?cate_id="+models.String(id))
		return
	}
	con.Success(c, "修改数据成功", "/admin/goodsTypeAttribute?id="+models.String(cateId))

}

// 删除商品属性
func (con GoodsTypeAttributeController) Delete(c *gin.Context) {

	//获取当前的类型id
	id, err1 := models.Int(c.Query("id"))
	cateId, err2 := models.Int(c.Query("cate_id"))
	if err1 != nil || err2 != nil {
		con.Error(c, "id获取异常", "/admin/goodsType")
		return
	}

	//根据id查找要删除的商品类型的属性
	goodsTypeAttribute := models.GoodsTypeAttribute{}
	models.DB.Where("id=?", id).Delete(&goodsTypeAttribute)

	con.Success(c, "删除数据成功", "/admin/goodsTypeAttribute?id="+models.String(cateId))

}
