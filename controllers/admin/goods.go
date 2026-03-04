package admin

import (
	"fmt"
	"ginshop02/models"
	"math"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var wg sync.WaitGroup

type GoodsController struct {
	BaseController
}

// 显示商品信息
func (con GoodsController) Index(c *gin.Context) {

	//分页查询
	page, _ := models.Int(c.Query("page"))
	if page == 0 {
		page = 1
	}
	//每一页显示的数据数量
	pageSize := 5
	where := "is_delete=0"

	//根据前台传过来的搜索值模糊查询数据
	keyword := c.Query("keyword")
	if len(keyword) > 0 {
		where += " AND title like \"%" + keyword + "%\""
	}

	goodsList := []models.Goods{}
	models.DB.Where(where).Offset((page - 1) * pageSize).Limit(pageSize).Find(&goodsList)

	//获取商品表的数据总数量，用于分页显示数据
	var count int64
	models.DB.Where(where).Table("goods").Count(&count)
	//如果查询到这一页有数据的话，再进行渲染
	if len(goodsList) > 0 {
		c.HTML(200, "admin/goods/index.html", gin.H{
			"goodsList":  goodsList,
			"totalPages": math.Ceil(float64(count) / float64(pageSize)), //根据获取的总数量计算显示的页数
			"page":       page,
			"keyword":    keyword,
		})
	} else {
		if page != 1 {
			c.Redirect(302, "/admin/goods")
		} else {
			c.HTML(200, "admin/goods/index.html", gin.H{
				"goodsList":  goodsList,
				"totalPages": math.Ceil(float64(count) / float64(pageSize)), //根据获取的总数量计算显示的页数
				"page":       page,
				"keyword":    keyword,
			})
		}
	}

}
func (con GoodsController) Add(c *gin.Context) {
	//获取所有的商品分类和子分类
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=0").Preload("GoodsCateItems").Find(&goodsCateList)

	//获取所有的颜色信息
	goodsColor := []models.GoodsColor{}
	models.DB.Find(&goodsColor)

	//获取所有的商品类型
	goodsType := []models.GoodsType{}
	models.DB.Find(&goodsType)

	c.HTML(200, "admin/goods/add.html", gin.H{
		"goodsCateList": goodsCateList,
		"goodsColor":    goodsColor,
		"goodsType":     goodsType,
	})
}

// 修改商品详情
func (con GoodsController) Edit(c *gin.Context) {

	//1、获取需要修改商品的Id
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "传入的Id没获取到", "/admin/goods/edit")
	}

	//2、获取修改的商品数据
	goods := models.Goods{Id: id}
	models.DB.Find(&goods)

	//3、获取需要修改的商品分类和子分类
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=0").Preload("GoodsCateItems").Find(&goodsCateList)

	//4、获取需要修改的商品颜色信息
	goodsColorSline := strings.Split(goods.GoodsColor, ",")
	goodsColorMap := make(map[string]string)
	//循环将获取到的商品的颜色Id存放在Map类型的切片中
	for _, v := range goodsColorSline {
		goodsColorMap[v] = v
	}
	goodsColor := []models.GoodsColor{}
	models.DB.Find(&goodsColor)
	for i := 0; i < len(goodsColor); i++ {
		//判断获取到的颜色ID在Map中是否存在，如果存在将Checked字段定义为true
		_, ok := goodsColorMap[models.String(goodsColor[i].Id)]
		if ok {
			goodsColor[i].Checked = true
		}
	}

	//5、获取需要修改的图库信息
	goodsImageList := []models.GoodsImage{}
	models.DB.Where("goods_id=?", goods.Id).Find(&goodsImageList)

	//6、获取需要修改的商品类型
	goodsType := []models.GoodsType{}
	models.DB.Find(&goodsType)

	//7、获取需要修改的商品类型的属性(规格和属性)
	goodsAttr := []models.GoodsAttr{}
	models.DB.Where("goods_id=?", goods.Id).Find(&goodsAttr)
	goodsAttrStr := ""

	//8、根据获取到的商品属性的Id生成对应的表单
	for _, v := range goodsAttr {
		if v.AttributeType == 1 {
			//如果商品类型的属性对应的录入方式是单行文本框的话，则生成对应的表单
			goodsAttrStr += fmt.Sprintf(`<li><span>%v: </span> <input type="hidden" name="attr_id_list" value="%v" />   <input type="text" name="attr_value_list" value="%v" /></li>`, v.AttributeTitle, v.AttributeId, v.AttributeValue)
		} else if v.AttributeType == 2 {
			//如果商品类型的属性对应的录入方式是多行文本框的话，则生成对应的表单
			goodsAttrStr += fmt.Sprintf(`<li><span>%v: 　</span><input type="hidden" name="attr_id_list" value="%v" />  <textarea cols="50" rows="3" name="attr_value_list">%v</textarea></li>`, v.AttributeTitle, v.AttributeId, v.AttributeValue)
		} else {
			//如果商品类型的属性对应的录入方式是下拉框的话，则生成对应的表单
			goodsTypeArttribute := models.GoodsTypeAttribute{}
			models.DB.Where("id=?", v.AttributeId).Find(&goodsTypeArttribute)
			//获取对应表单的数据
			attrValueSlice := strings.Split(goodsTypeArttribute.AttrValue, "\n")
			//拼接字符串用于前端代码页面的数据显示
			goodsAttrStr += fmt.Sprintf(`<li><span>%v: </span>  <input type="hidden" name="attr_id_list" value="%v" /> `, v.AttributeTitle, v.AttributeId)
			goodsAttrStr += fmt.Sprintf(`<select name="attr_value_list">`)
			for i := 0; i < len(attrValueSlice); i++ {
				//判断下拉框中的值是还是否，并进行对应的选中
				if attrValueSlice[i] == v.AttributeValue {
					goodsAttrStr += fmt.Sprintf(`<option value="%v" selected >%v</option>`, attrValueSlice[i], attrValueSlice[i])
				} else {
					goodsAttrStr += fmt.Sprintf(`<option value="%v">%v</option>`, attrValueSlice[i], attrValueSlice[i])
				}
			}
			goodsAttrStr += fmt.Sprintf(`</select>`)
			goodsAttrStr += fmt.Sprintf(`</li>`)
		}
	}

	c.HTML(200, "admin/goods/edit.html", gin.H{
		"goodsCateList":  goodsCateList,  //所有的商品分类和子分类
		"goodsColor":     goodsColor,     //商品颜色信息
		"goodsType":      goodsType,      //商品类型
		"goods":          goods,          //商品详情
		"goodsImageList": goodsImageList, //商品图库信息
		"goodsAttr":      goodsAttr,      //商品类型的属性(商品的规格和属性)
		"goodsAttrStr":   goodsAttrStr,   //商品类型的属性拼接的前端代码

		"prevPage": c.Request.Referer(), //获取上一页的地址
	})
}

// 执行添加的操作
// 接收富文本编辑器传入的图片
func (con GoodsController) DoAdd(c *gin.Context) {

	title := c.PostForm("title")
	subTitle := c.PostForm("sub_title")
	goodsSn := c.PostForm("goods_sn")
	cateId, _ := models.Int(c.PostForm("cate_id"))
	goodsNumber, _ := models.Int(c.PostForm("goods_number"))
	//注意小数点
	marketPrice, _ := models.Float(c.PostForm("market_price"))
	price, _ := models.Float(c.PostForm("price"))

	relationGoods := c.PostForm("relation_goods")
	goodsAttr := c.PostForm("goods_attr")
	goodsVersion := c.PostForm("goods_version")
	goodsGift := c.PostForm("goods_gift")
	goodsFitting := c.PostForm("goods_fitting")
	//获取的是切片
	goodsColorArr := c.PostFormArray("goods_color") //图片

	goodsKeywords := c.PostForm("goods_keywords")
	goodsDesc := c.PostForm("goods_desc")
	goodsContent := c.PostForm("goods_content")
	isDelete, _ := models.Int(c.PostForm("is_delete"))
	isHot, _ := models.Int(c.PostForm("is_hot"))
	isBest, _ := models.Int(c.PostForm("is_best"))
	isNew, _ := models.Int(c.PostForm("is_new"))
	goodsTypeId, _ := models.Int(c.PostForm("goods_type_id"))
	sort, _ := models.Int(c.PostForm("sort"))
	status, _ := models.Int(c.PostForm("status"))
	addTime := int(models.GetUnix())

	//将获取到的颜色切片转换为字符串，使用逗号进行分割
	goodsColorStr := strings.Join(goodsColorArr, ",")
	//上传获取到的图片
	goodsImg, _ := models.UplodImg(c, "goods_img")
	//如果获取到图片的话，则生成缩略图
	if len(goodsImg) > 0 {
		//判断是否开启了oss存储,如果没有开启的话，则缩略图保存到本地
		if models.GetOssStatus() != 1 {
			wg.Add(1)
			//开启携程运行生成缩略图的操作
			go func() {
				models.ResizeGoodsImage(goodsImg)
				wg.Done()
			}()
		}
	}

	//将获取到的数据放到对应的结构体中
	goods := models.Goods{
		Title:         title,
		SubTitle:      subTitle,
		GoodsSn:       goodsSn,
		CateId:        cateId,
		ClickCount:    100,
		GoodsNumber:   goodsNumber,
		MarketPrice:   marketPrice,
		Price:         price,
		RelationGoods: relationGoods,
		GoodsAttr:     goodsAttr,
		GoodsVersion:  goodsVersion,
		GoodsGift:     goodsGift,
		GoodsFitting:  goodsFitting,
		GoodsKeywords: goodsKeywords,
		GoodsDesc:     goodsDesc,
		GoodsContent:  goodsContent,
		IsDelete:      isDelete,
		IsHot:         isHot,
		IsBest:        isBest,
		IsNew:         isNew,
		GoodsTypeId:   goodsTypeId,
		Sort:          sort,
		Status:        status,
		AddTime:       addTime,
		GoodsColor:    goodsColorStr,
		GoodsImg:      goodsImg,
	}

	//保存到数据库
	err := models.DB.Create(&goods).Error
	if err != nil {
		con.Error(c, "增加失败", "/admin/goods/add")
		return
	}

	wg.Add(1)
	go func() {
		//增加图库信息
		goodsImageList := c.PostFormArray("goods_image_list")
		for _, v := range goodsImageList {
			goodsImageObj := models.GoodsImage{}
			goodsImageObj.GoodsId = goods.Id
			goodsImageObj.ImgUrl = v
			goodsImageObj.ColorId = 0
			goodsImageObj.Sort = 10
			goodsImageObj.AddTime = int(models.GetUnix())
			models.DB.Create(&goodsImageObj)

		}
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		//增加商品类型属性信息(规格包装)
		attrIdList := c.PostFormArray("attr_id_list")       //商品类型属性的id
		attrValueList := c.PostFormArray("attr_value_list") //商品类型属性的值

		for i := 0; i < len(attrIdList); i++ {
			goodsTypeAttributeId, attributeIdErr := models.Int(attrIdList[i])
			if attributeIdErr == nil {
				//根据ID取值，获取所有的商品类型属性的值
				goodsTypeAttributeObj := models.GoodsTypeAttribute{Id: goodsTypeAttributeId}
				models.DB.Find(&goodsTypeAttributeObj)

				goodsAttrObj := models.GoodsAttr{}
				goodsAttrObj.GoodsId = goods.Id
				goodsAttrObj.AttributeTitle = goodsTypeAttributeObj.Title
				goodsAttrObj.AttributeType = goodsTypeAttributeObj.AttrType
				goodsAttrObj.AttributeId = goodsTypeAttributeObj.Id
				goodsAttrObj.AttributeCateId = goodsTypeAttributeObj.CateId
				goodsAttrObj.AttributeValue = attrValueList[i]
				goodsAttrObj.Status = 1
				goodsAttrObj.Sort = 10
				goodsAttrObj.AddTime = int(models.GetUnix())
				models.DB.Create(&goodsAttrObj)

			}
		}
		wg.Done()
	}()

	wg.Wait()
	con.Success(c, "数据增加成功", "/admin/goods")
}

// 修改对应的商品数据
func (con GoodsController) DoEdit(c *gin.Context) {
	id, err1 := models.Int(c.PostForm("id"))
	if err1 != nil {
		con.Error(c, "没有获取到需要修改的商品ID", "/admin/goods/edit")
		return
	}

	prevPage := c.PostForm("prevPage") //获取上次访问的url地址
	title := c.PostForm("title")
	subTitle := c.PostForm("sub_title")
	goodsSn := c.PostForm("goods_sn")
	cateId, _ := models.Int(c.PostForm("cate_id"))
	goodsNumber, _ := models.Int(c.PostForm("goods_number"))
	//注意小数点
	marketPrice, _ := models.Float(c.PostForm("market_price"))
	price, _ := models.Float(c.PostForm("price"))

	relationGoods := c.PostForm("relation_goods")
	goodsAttr := c.PostForm("goods_attr")
	goodsVersion := c.PostForm("goods_version")
	goodsGift := c.PostForm("goods_gift")
	goodsFitting := c.PostForm("goods_fitting")
	//获取的是切片
	goodsColorArr := c.PostFormArray("goods_color") //图片

	goodsKeywords := c.PostForm("goods_keywords")
	goodsDesc := c.PostForm("goods_desc")
	goodsContent := c.PostForm("goods_content")
	isDelete, _ := models.Int(c.PostForm("is_delete"))
	isHot, _ := models.Int(c.PostForm("is_hot"))
	isBest, _ := models.Int(c.PostForm("is_best"))
	isNew, _ := models.Int(c.PostForm("is_new"))
	goodsTypeId, _ := models.Int(c.PostForm("goods_type_id"))
	sort, _ := models.Int(c.PostForm("sort"))
	status, _ := models.Int(c.PostForm("status"))
	addTime := int(models.GetUnix())

	//将获取到的颜色切片转换为字符串，使用逗号进行分割
	goodsColorStr := strings.Join(goodsColorArr, ",")

	//获取需要修改的商品数据
	goods := models.Goods{Id: id}
	models.DB.Find(&goods)

	//修改数据DoEdit
	goods.Title = title
	goods.SubTitle = subTitle
	goods.GoodsSn = goodsSn
	goods.CateId = cateId
	goods.ClickCount = 100
	goods.GoodsNumber = goodsNumber
	goods.MarketPrice = marketPrice
	goods.Price = price
	goods.RelationGoods = relationGoods
	goods.GoodsAttr = goodsAttr
	goods.GoodsVersion = goodsVersion
	goods.GoodsGift = goodsGift
	goods.GoodsFitting = goodsFitting
	goods.GoodsKeywords = goodsKeywords
	goods.GoodsDesc = goodsDesc
	goods.GoodsContent = goodsContent
	goods.IsDelete = isDelete
	goods.IsHot = isHot
	goods.IsBest = isBest
	goods.IsNew = isNew
	goods.GoodsTypeId = goodsTypeId
	goods.Sort = sort
	goods.Status = status
	goods.AddTime = addTime
	goods.GoodsColor = goodsColorStr

	//上传获取到的图片
	goodsImg, err2 := models.UplodImg(c, "goods_img")
	if len(goodsImg) > 0 && err2 == nil {
		//对图片进行替换修改
		goods.GoodsImg = goodsImg
		if models.GetOssStatus() != 1 {
			wg.Add(1)
			//开启携程运行生成缩略图的操作
			go func() {
				models.ResizeGoodsImage(goodsImg)
				wg.Done()
			}()
		}

	}
	//保存到数据库
	err := models.DB.Save(&goods).Error
	if err != nil {
		con.Error(c, "修改失败", "/admin/goods/edit?id="+models.String(id))
		return
	}

	wg.Add(1)
	go func() {
		//增加图库信息
		goodsImageList := c.PostFormArray("goods_image_list")
		for _, v := range goodsImageList {
			goodsImageObj := models.GoodsImage{}
			goodsImageObj.GoodsId = goods.Id
			goodsImageObj.ImgUrl = v
			goodsImageObj.ColorId = 0
			goodsImageObj.Sort = 10
			goodsImageObj.AddTime = int(models.GetUnix())
			models.DB.Create(&goodsImageObj)

		}
		wg.Done()
	}()

	//先删除原有的商品类型对应的属性
	goodsAttrObj := models.GoodsAttr{}
	models.DB.Where("goods_id=?", goods.Id).Delete(&goodsAttrObj)

	wg.Add(1)
	go func() {
		//增加商品类型属性信息(规格包装)
		attrIdList := c.PostFormArray("attr_id_list")       //商品类型属性的id
		attrValueList := c.PostFormArray("attr_value_list") //商品类型属性的值

		for i := 0; i < len(attrIdList); i++ {
			goodsTypeAttributeId, attributeIdErr := models.Int(attrIdList[i])
			if attributeIdErr == nil {
				//根据ID取值，获取所有的商品类型属性的值
				goodsTypeAttributeObj := models.GoodsTypeAttribute{Id: goodsTypeAttributeId}
				models.DB.Find(&goodsTypeAttributeObj)

				goodsAttrObj := models.GoodsAttr{}

				goodsAttrObj.GoodsId = goods.Id
				goodsAttrObj.AttributeTitle = goodsTypeAttributeObj.Title
				goodsAttrObj.AttributeType = goodsTypeAttributeObj.AttrType
				goodsAttrObj.AttributeId = goodsTypeAttributeObj.Id
				goodsAttrObj.AttributeCateId = goodsTypeAttributeObj.CateId
				goodsAttrObj.AttributeValue = attrValueList[i]
				goodsAttrObj.Status = 1
				goodsAttrObj.Sort = 10
				goodsAttrObj.AddTime = int(models.GetUnix())
				models.DB.Create(&goodsAttrObj)

			}
		}
		wg.Done()
	}()

	wg.Wait()

	if len(prevPage) > 0 {
		con.Success(c, "数据增加成功", prevPage)
	} else {
		con.Success(c, "数据增加成功", "/admin/goods")
	}

}

// 处理前台传过来的商品类型，根据商品类型获取对应的商品属性
func (con GoodsController) GoodsTypeAttribute(c *gin.Context) {
	cateId, err1 := models.Int(c.Query("cateId"))
	goodsTypeAttribute := []models.GoodsTypeAttribute{}
	err2 := models.DB.Where("cate_id=?", cateId).Find(&goodsTypeAttribute).Error
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"result":  "",
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"result":  goodsTypeAttribute,
		})
	}
}

// 富文本编辑器上传图片
func (con GoodsController) EditorImageUpload(c *gin.Context) {
	imgDir, err := models.UplodImg(c, "file")
	if err != nil {
		c.JSON(200, gin.H{
			"link": "",
		})
		return
	}
	//判断是否开启的oss存储
	if models.GetOssStatus() != 1 {
		wg.Add(1)
		go func() {
			models.ResizeGoodsImage(imgDir)
			wg.Done()
		}()
		c.JSON(http.StatusOK, gin.H{
			"link": imgDir,
			"url":  imgDir,
		})
	} else {
		c.JSON(200, gin.H{
			"link": models.GetSettingFromColumn("OssDomain") + imgDir,
			"url":  models.GetSettingFromColumn("OssDomain") + imgDir,
		})
	}

}

// 图库上传图片
func (con GoodsController) GoodsImageUpload(c *gin.Context) {
	imgDir, err := models.UplodImg(c, "file")
	if err != nil {
		c.JSON(200, gin.H{
			"link": "",
		})
		return
	}
	//判断是否开启的oss存储
	if models.GetOssStatus() != 1 {
		wg.Add(1)
		go func() {
			models.ResizeGoodsImage(imgDir)
			wg.Done()
		}()
	}
	c.JSON(200, gin.H{
		"link": imgDir,
		"url":  imgDir,
	})

}

// 处理前端传来的ajax请求修改图片颜色
func (con GoodsController) ChangeGoodsImageColor(c *gin.Context) {
	goodsImageId, err1 := models.Int(c.Query("goods_image_id")) //获取图片ID
	colorId, err2 := models.Int(c.Query("color_id"))            //获取颜色ID

	//根据传过来的图片id查找对应的数据
	goodsImage := models.GoodsImage{Id: goodsImageId}
	models.DB.Find(&goodsImage)
	goodsImage.ColorId = colorId              //修改图片对应的颜色的值
	err3 := models.DB.Save(&goodsImage).Error //保存数据

	//异常监听
	if err1 != nil || err2 != nil || err3 != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":  "数据更新失败",
			"success": false,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"result":  "数据更新成功",
			"success": true,
		})
	}
}

// 处理前端ajax请求删除图片
func (con GoodsController) RemoveGoodsImage(c *gin.Context) {
	goodsImageId, err1 := models.Int(c.Query("goods_image_id"))

	//根据前台传来的图片Id查找对应的图片数据
	goodsImage := models.GoodsImage{Id: goodsImageId}
	err2 := models.DB.Delete(&goodsImage).Error

	if err1 != nil || err2 != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":  "数据删除失败",
			"success": false,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"result":  "数据删成功",
			"success": true,
		})
	}

}

// 执行删除操作
func (con GoodsController) Delete(c *gin.Context) {
	id, err1 := models.Int(c.Query("id"))
	fmt.Println(id)
	if err1 != nil {
		con.Error(c, "传入的Id没获取到", "/admin/goods")
		return
	}
	//根据id找到需要进行删除的数据
	goods := models.Goods{Id: id}
	models.DB.Find(&goods)
	goods.IsDelete = 1 //修改数据的字段进行软删除
	goods.Status = 0
	//保存数据到数据库
	models.DB.Save(&goods)

	prevPage := c.Request.Referer()
	if len(prevPage) > 0 {
		con.Success(c, "数据删除成功", prevPage)
	} else {
		con.Success(c, "数据删除成功", "/admin/goods")
	}

}
