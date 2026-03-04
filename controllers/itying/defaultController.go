package itying

import (
	"ginshop02/models"
	"os"

	"github.com/gin-gonic/gin"
	. "github.com/hunterhug/go_image"
	qrcode "github.com/skip2/go-qrcode"
)

type DefaultController struct {
	BaseController
}

func (con DefaultController) Index(c *gin.Context) {
	//查询nav表获取所有的顶部导航数据
	// 查询条件为导航位置为顶部(position:1),状态为显示(status:1)

	//【挪到了base.go中】判断reids缓存服务器是否存在数据
	//topNavList := []models.Nav{}
	// if hasTopNavList := models.CacheDb.Get("topNavList", &topNavList); !hasTopNavList {
	// 	models.DB.Where("status=1 AND position=1").Find(&topNavList) //在数据库中进行查找
	// 	//将查询到的数据缓存再redis中，时间为60*60:表示一个小时
	// 	models.CacheDb.Set("topNavList", topNavList, 60*60)
	// }

	//获取轮播图的数据
	focusList := []models.Focus{}
	//判断reids缓存服务器是否存在数据
	if hasFocusList := models.CacheDb.Get("focusList", &focusList); !hasFocusList {
		models.DB.Where("status=1 AND focus_type=1").Find(&focusList)
		models.CacheDb.Set("focusList", focusList, 60*60)
	}

	//【挪到了base.go中】获取商品分类数据,
	// goodsCateList := []models.GoodsCate{}
	// //判断reids缓存服务器是否存在数据
	// if hasGoodsCateList := models.CacheDb.Get("goodsCateList", &goodsCateList); !hasGoodsCateList {
	// 	models.DB.Where("pid=0 AND status=1").Order("sort DESC").Preload("GoodsCateItems", func(db *gorm.DB) *gorm.DB {
	// 		return db.Where("goods_cate.status=1").Order("goods_cate.sort DESC")
	// 	}).Find(&goodsCateList)
	// 	models.CacheDb.Set("goodsCateList", &goodsCateList, 60*60)
	// }

	//【挪到了base.go中】获取中间导航数据
	// middleNavList := []models.Nav{}
	// //判断缓存服务器是否存在数据
	// if hasMiddleNavList := models.CacheDb.Get("middleNavList", &middleNavList); !hasMiddleNavList {
	// 	models.DB.Where("status=1 AND position=2").Find(&middleNavList)

	// 	for i := 0; i < len(middleNavList); i++ {
	// 		//获取Nav表的Relation字段的值(使用strings.ReplaceAll()将所有的中文逗号替换成英文逗号)
	// 		relation := strings.ReplaceAll(middleNavList[i].Relation, "，", ",")
	// 		relationIds := strings.Split(relation, ",") //使用","进行分割
	// 		//根据获取到的商品id获取对应的商品数据
	// 		goodsList := []models.Goods{}
	// 		models.DB.Where("id in ?", relationIds).Select("id,title,goods_img,price").Find(&goodsList)
	// 		//将获取到的商品数据绑定到Nav的结构体GoodsItems中
	// 		middleNavList[i].GoodsItems = goodsList
	// 	}
	// 	//将数据缓存到redis服务器中
	// 	models.CacheDb.Set("middleNavList", &middleNavList, 60*60)
	// }
	//获取手机数据
	phoneList := []models.Goods{}
	if hasPhoneList := models.CacheDb.Get("phoneList", &phoneList); !hasPhoneList {
		phoneList = models.GetGoodsByCategory(23, "best", 8)
		models.CacheDb.Set("phoneList", phoneList, 60*60)
	}

	//获取其他数据
	otherList := []models.Goods{}
	if hasOtherList := models.CacheDb.Get("otherList", &otherList); !hasOtherList {
		otherList = models.GetGoodsByCategory(28, "best", 4)
		models.CacheDb.Set("otherList", otherList, 60*60)
	}

	//渲染数据到前台页面
	con.Render(c, "itying/index/index.html", gin.H{
		//"topNavList":    topNavList,
		"focusList": focusList,
		//"goodsCateList": goodsCateList,
		//"middleNavList": middleNavList,
		"phoneList": phoneList,
		"otherList": otherList,
	})

}

func (con DefaultController) New(c *gin.Context) {

}

func (con DefaultController) Thumbnail1(c *gin.Context) {
	filename := "./static/upload/20250918/0.png"
	savepath := "./static/upload/20250918/0_600.png"
	err := ScaleF2F(filename, savepath, 600)
	if err != nil {
		c.String(200, "生成图片失败")
		return
	}
	c.String(200, "生成图片成功")
}

func (con DefaultController) Thumbnail2(c *gin.Context) {
	filename := "./static/upload/20250918/0.png"
	savepath := "./static/upload/20250918/0_400.png"
	err := ThumbnailF2F(filename, savepath, 400, 200)
	if err != nil {
		c.String(200, "生成图片失败")
		return
	}
	c.String(200, "生成图片成功")
}

// 生成二维码，不保存到本地
func (con DefaultController) Qrcode1(c *gin.Context) {
	var png []byte
	png, err := qrcode.Encode("https://www.baidu.com", qrcode.Medium, 256)
	if err != nil {
		c.String(200, "生成图片失败")
		return
	}
	c.String(200, string(png))
}

// 生成二维码，保存到本地
func (con DefaultController) Qrcode2(c *gin.Context) {
	//二维码的保存路径
	savepath := "static/upload/20250918/qrcode.png"
	//生成二维码,并且保存到本地
	err := qrcode.WriteFile("https://www.baidu.com", qrcode.Medium, 256, savepath)
	if err != nil {
		c.String(200, "生成图片失败")
		return
	}
	//从本地读取二维码到前端页面
	file, _ := os.ReadFile(savepath)
	c.String(200, string(file))
}
