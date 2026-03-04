package itying

import (
	"fmt"
	"ginshop02/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BaseController struct{}

func (con BaseController) Render(c *gin.Context, tpl string, data map[string]interface{}) {
	//1、查询nav表获取所有的顶部导航数据
	// 查询条件为导航位置为顶部(position:1),状态为显示(status:1)
	topNavList := []models.Nav{}
	//判断reids缓存服务器是否存在数据
	if hasTopNavList := models.CacheDb.Get("topNavList", &topNavList); !hasTopNavList {
		models.DB.Where("status=1 AND position=1").Find(&topNavList) //在数据库中进行查找
		//将查询到的数据缓存再redis中，时间为60*60:表示一个小时
		models.CacheDb.Set("topNavList", topNavList, 60*60)
	}

	//2、获取商品分类数据
	goodsCateList := []models.GoodsCate{}
	//判断reids缓存服务器是否存在数据
	if hasGoodsCateList := models.CacheDb.Get("goodsCateList", &goodsCateList); !hasGoodsCateList {
		models.DB.Where("pid=0 AND status=1").Order("sort DESC").Preload("GoodsCateItems", func(db *gorm.DB) *gorm.DB {
			return db.Where("goods_cate.status=1").Order("goods_cate.sort DESC")
		}).Find(&goodsCateList)
		models.CacheDb.Set("goodsCateList", &goodsCateList, 60*60)
	}

	//3、获取中间导航数据
	middleNavList := []models.Nav{}
	//判断缓存服务器是否存在数据
	if hasMiddleNavList := models.CacheDb.Get("middleNavList", &middleNavList); !hasMiddleNavList {
		models.DB.Where("status=1 AND position=2").Find(&middleNavList)

		for i := 0; i < len(middleNavList); i++ {
			//获取Nav表的Relation字段的值(使用strings.ReplaceAll()将所有的中文逗号替换成英文逗号)
			relation := strings.ReplaceAll(middleNavList[i].Relation, "，", ",")
			relationIds := strings.Split(relation, ",") //使用","进行分割
			//根据获取到的商品id获取对应的商品数据
			goodsList := []models.Goods{}
			models.DB.Where("id in ?", relationIds).Select("id,title,goods_img,price").Find(&goodsList)
			//将获取到的商品数据绑定到Nav的结构体GoodsItems中
			middleNavList[i].GoodsItems = goodsList
		}
		//将数据缓存到redis服务器中
		models.CacheDb.Set("middleNavList", &middleNavList, 60*60)
	}

	//获取cookie中保存的用户数据
	user := models.User{}
	isLogin := models.Cookie.Get(c, "userinfo", &user)
	var userinfo string
	//表示根据手机号查找到了数据，并且手机号的长度为11位
	if isLogin && len(user.Phone) == 11 {
		userinfo = fmt.Sprintf(`
		<li class="userinfo">
			<a href="#">%v</a>		

			<i class="i"></i>
			<ol>
				<li><a href="#">个人中心</a></li>

				<li><a href="#">喜欢</a></li>

				<li><a href="/pass/loginOut">退出登录</a></li>
			</ol>								
		</li> `, user.Phone)
	} else {
		userinfo = fmt.Sprintf(`
		<li><a href="/pass/login">登录</a></li>
		<li>|</li>
		<li><a href="/pass/registerStep1">注册</a></li>`)
	}

	//获取用户访问的url地址，使用","进行分割，只取前面的URL地址
	pathName := strings.Split(c.Request.URL.String(), "?")[0]

	renderData := gin.H{
		"topNavList":    topNavList,
		"goodsCateList": goodsCateList,
		"middleNavList": middleNavList,
		"userinfo":      userinfo,
		"pathName":      pathName,
	}

	//循环将获取到的新的数据添加到前端渲染页面的map集合中
	for key, value := range data {
		renderData[key] = value
	}

	//渲染前端页面
	c.HTML(http.StatusOK, tpl, renderData)
}
