package itying

import (
	"ginshop02/models"
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	BaseController
}

func (con ProductController) Category(c *gin.Context) {

	//进行分页显示数据
	page, _ := models.Int(c.Query("page"))
	if page == 0 {
		page = 1
	}
	//每一页显示的数据数量
	pageSize := 5

	//获取请页面id的值，然后根据商品分类id查找对应的商品详情
	cateId, _ := models.Int(c.Param("id"))

	//获取当前分类的数据
	currentCate := models.GoodsCate{}
	models.DB.Where("id=?", cateId).Find(&currentCate)

	//获取二级分类的数据
	subGoodsCate := []models.GoodsCate{}
	var tempSlice []int
	if currentCate.Pid == 0 {
		models.DB.Where("pid=?", currentCate.Id).Find(&subGoodsCate)
		for i := 0; i < len(subGoodsCate); i++ {
			//将二级分类的数据id放入到tempSlice切片中
			tempSlice = append(tempSlice, subGoodsCate[i].Id)
		}
	} else {
		//获取兄弟分类的数据
		models.DB.Where("pid=?", currentCate.Pid).Find(&subGoodsCate)
	}
	tempSlice = append(tempSlice, cateId) //将当前分类的id也放入到切片中
	where := "cate_id in ?"               //设置where条件进行查询

	goodsList := []models.Goods{}
	models.DB.Where(where, tempSlice).Offset((page - 1) * pageSize).Limit(pageSize).Find(&goodsList)

	tpl := "itying/product/list.html" //页面跳转的URL地址
	//定义跳转的模板
	if currentCate.Template != "" {
		tpl = currentCate.Template
	}

	//获取商品表的数据总数量，用于分页显示数据
	var count int64
	models.DB.Where(where, tempSlice).Table("goods").Count(&count)

	con.Render(c, tpl, gin.H{
		"page":         page,
		"goodsList":    goodsList,
		"subGoodsCate": subGoodsCate,
		"currentCate":  currentCate,
		"totalPages":   math.Ceil(float64(count) / float64(pageSize)), //根据获取的总数量计算显示的页数
	})

}

func (con ProductController) Detail(c *gin.Context) {
	//获取前端页面传过来的商品ID
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		c.Redirect(302, "/")
		c.Abort()
	}
	//1、获取商品信息
	goods := models.Goods{Id: id}
	models.DB.Find(&goods)

	//2、获取关联商品
	relationGoods := []models.Goods{}
	goods.RelationGoods = strings.ReplaceAll(goods.RelationGoods, "，", ",")
	relationIds := strings.Split(goods.RelationGoods, ",")
	models.DB.Where("id in ?", relationIds).Select("id,title,price,goods_version").Find(&relationGoods)
	//3、获取关联赠品
	goodsGift := []models.Goods{}
	goods.GoodsGift = strings.ReplaceAll(goods.GoodsGift, "，", ",")
	giftIds := strings.Split(goods.GoodsGift, ",")
	models.DB.Where("id in ?", giftIds).Select("id,title,price,goods_version").Find(&goodsGift)
	//4、获取关联颜色
	goodsColor := []models.GoodsColor{}
	goods.GoodsColor = strings.ReplaceAll(goods.GoodsColor, "，", ",")
	colorIds := strings.Split(goods.GoodsColor, ",")
	models.DB.Where("id in ?", colorIds).Find(&goodsColor)

	//5、获取关联配件
	goodsFitting := []models.Goods{}
	goods.GoodsFitting = strings.ReplaceAll(goods.GoodsFitting, "，", ",")
	fittingIds := strings.Split(goods.GoodsFitting, ",")
	models.DB.Where("id in ?", fittingIds).Select("id,title,price,goods_version").Find(&goodsFitting)
	//6、获取商品关联图片
	goodsImage := []models.GoodsImage{}
	models.DB.Where("goods_id=?", goods.Id).Limit(6).Find(&goodsImage)
	//7、获取商品规格信息
	goodsAttr := []models.GoodsAttr{}
	models.DB.Where("goods_id=?", goods.Id).Find(&goodsAttr)

	//8、获取商品的更多属性的值
	goodsAttrStr := goods.GoodsAttr
	goodsAttrStr = strings.ReplaceAll(goodsAttrStr, "，", ",")
	goodsAttrStr = strings.ReplaceAll(goodsAttrStr, "：", ":")

	var goodsItemAttrList []models.GoodsItemAttr //实例化结构体对象GoodsItemAttr
	if strings.Contains(goodsAttrStr, ":") {

		goodsItemAttrSlice := strings.Split(goodsAttrStr, "|") //根据"|"进行拆分字符串

		goodsItemAttrList = make([]models.GoodsItemAttr, len(goodsItemAttrSlice)) //使用make为切片分配存储空间,否则的话会报错

		for i := 0; i < len(goodsItemAttrSlice); i++ {
			tempSlice := strings.Split(goodsItemAttrSlice[i], ":")
			goodsItemAttrList[i].Cate = tempSlice[0]

			listSlice := strings.Split(tempSlice[1], ",")
			goodsItemAttrList[i].List = listSlice
		}
	}
	// c.JSON(200, gin.H{
	// 	"goodsItemAttrList": goodsItemAttrList,
	// })

	//渲染的前端页面
	tpl := "itying/product/detail.html"
	con.Render(c, tpl, gin.H{
		"goods":             goods,
		"relationGoods":     relationGoods,
		"goodsGift":         goodsGift,
		"goodsColor":        goodsColor,
		"goodsFitting":      goodsFitting,
		"goodsImage":        goodsImage,
		"goodsAttr":         goodsAttr,
		"goodsItemAttrList": goodsItemAttrList,
	})
}

// 处理前端ajax传过来的商品Id和商品颜色Id
func (con ProductController) GetImgList(c *gin.Context) {
	//获取商品ID和商品颜色ID
	goodsId, err1 := models.Int(c.Query("goods_id"))
	colorId, err2 := models.Int(c.Query("color_id"))

	//获取商品ID和商品颜色ID对应的图片信息
	goodsImageList := []models.GoodsImage{}
	err3 := models.DB.Where("goods_id=? AND color_id=?", goodsId, colorId).Find(&goodsImageList).Error

	if err1 != nil || err2 != nil || err3 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"result":  "",
			"msg":     "参数传入错误",
		})
	} else {
		//如果该商品下没有绑定的商品图片，则返回该商品绑定的所有图库信息
		if len(goodsImageList) == 0 {
			models.DB.Where("goods_id=?", goodsId).Find(&goodsImageList)
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"result":  goodsImageList,
			"msg":     "数据获取成功",
		})
	}

}
