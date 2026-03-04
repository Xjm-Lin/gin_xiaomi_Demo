package routers

import (
	"ginshop02/controllers/itying"
	"ginshop02/middleware"

	"github.com/gin-gonic/gin"
)

func DefaultRouters(r *gin.Engine) {
	//创建路由,并且给路由分组,default分组
	defaultRouters := r.Group("/")
	{
		defaultRouters.GET("/", itying.DefaultController{}.Index)
		defaultRouters.GET("/news", itying.DefaultController{}.New)
		//处理图片的路由
		defaultRouters.GET("/thumbnail", itying.DefaultController{}.Thumbnail2)
		//处理二维码的路由
		defaultRouters.GET("/qrcode", itying.DefaultController{}.Qrcode2)

		//根据商品分类显示对应的商品详情
		defaultRouters.GET("/category:id", itying.ProductController{}.Category)
		//获取商品关联的赠品颜色等数据
		defaultRouters.GET("/detail", itying.ProductController{}.Detail)

		//处理前端ajax的请求
		defaultRouters.GET("/product/getImgList", itying.ProductController{}.GetImgList)

		//购物车相关操作的路由
		//显示购物车数据
		defaultRouters.GET("/cart", itying.CartController{}.Get)
		//添加购物车
		defaultRouters.GET("/cart/addCart", itying.CartController{}.AddCart)

		//添加到购物车成功的提示界面
		defaultRouters.GET("/cart/successTip", itying.CartController{}.AddCartSuccess)

		//增加购物车商品数量的路由
		defaultRouters.GET("/cart/incCart", itying.CartController{}.IncCart)
		//减少购物车商品数量的路由
		defaultRouters.GET("/cart/decCart", itying.CartController{}.DecCart)

		//改变数据状态
		defaultRouters.GET("/cart/changeOneCart", itying.CartController{}.ChangeOneCart)
		//全选反选
		defaultRouters.GET("/cart/changeAllCart", itying.CartController{}.ChangeAllCart)
		//删除购物车数据
		defaultRouters.GET("/cart/delCart", itying.CartController{}.DelCart)

		//用户注册的路由
		defaultRouters.GET("/pass/login", itying.PassController{}.Login)                     //用户登录的路由
		defaultRouters.GET("/pass/captcha", itying.PassController{}.Captcha)                 //获取图形的验证码
		defaultRouters.GET("/pass/sendCode", itying.PassController{}.SendCode)               //注册第一步验证发送验证码
		defaultRouters.GET("/pass/validateSmsCode", itying.PassController{}.ValidateSmsCode) //注册第二步验证发送验证码

		defaultRouters.POST("/pass/doRegister", itying.PassController{}.DoRegister) //第三步注册提交的路由
		defaultRouters.POST("/pass/doLogin", itying.PassController{}.DoLogin)       //注册成功之后，处理用户首页的登录操作
		defaultRouters.GET("/pass/loginOut", itying.PassController{}.LoginOut)      //退出登录

		defaultRouters.GET("/pass/registerStep1", itying.PassController{}.RegisterStep1) //注册第一步
		defaultRouters.GET("/pass/registerStep2", itying.PassController{}.RegisterStep2) //注册第一步
		defaultRouters.GET("/pass/registerStep3", itying.PassController{}.RegisterStep3) //注册第一步

		//购物车结算的路由，中间件用于判断用户是否登录
		defaultRouters.GET("/buy/checkout", middleware.InitUserAuthMiddleWare, itying.BuyController{}.Checkout)
		//购物车界面点击结算进行商品结算的路由
		defaultRouters.POST("/buy/doCheckout", middleware.InitUserAuthMiddleWare, itying.BuyController{}.DoCheckout)
		//支付的路由
		defaultRouters.GET("/buy/pay", middleware.InitUserAuthMiddleWare, itying.BuyController{}.Pay)
		//查看订单的支付状态
		defaultRouters.GET("/buy/orderPayStatus", middleware.InitUserAuthMiddleWare, itying.BuyController{}.OrderPayStatus)

		//支付宝支付
		defaultRouters.GET("/alipay", middleware.InitUserAuthMiddleWare, itying.AlipayController{}.Alipay)
		defaultRouters.POST("/alipayNotify", itying.AlipayController{}.AlipayNotify)
		defaultRouters.GET("/alipayReturn", middleware.InitUserAuthMiddleWare, itying.AlipayController{}.AlipayReturn)

		//微信支付
		defaultRouters.GET("/wxpay", middleware.InitUserAuthMiddleWare, itying.WxpayController{}.Wxpay)
		defaultRouters.POST("/wxpay/notify", itying.WxpayController{}.WxpayNotify)

		//结算界面添加收获地址的路由
		defaultRouters.POST("/address/addAddress", middleware.InitUserAuthMiddleWare, itying.AddressController{}.AddAddress)
		//修改用户的收货地址
		defaultRouters.POST("/address/editAddress", middleware.InitUserAuthMiddleWare, itying.AddressController{}.EditAddress)
		//处理用户默认的收货地址
		defaultRouters.GET("/address/changeDefaultAddress", middleware.InitUserAuthMiddleWare, itying.AddressController{}.ChangeDefaultAddress)
		//修改收货地址的时候，给地址ID查找对应的收货地址
		defaultRouters.GET("/address/getOneAddressList", middleware.InitUserAuthMiddleWare, itying.AddressController{}.GetOneAddressList)

		//显示用户信息
		defaultRouters.GET("/user", middleware.InitUserAuthMiddleWare, itying.UserController{}.Index)
		defaultRouters.GET("/user/order", middleware.InitUserAuthMiddleWare, itying.UserController{}.OrderList)
		defaultRouters.GET("/user/orderinfo", middleware.InitUserAuthMiddleWare, itying.UserController{}.OrderInfo)

		//Elasticsearch全文搜索引擎
		defaultRouters.GET("/search", itying.SearchController{}.Index)
		defaultRouters.GET("/search/getOne", itying.SearchController{}.GetOne)
		defaultRouters.GET("/search/addGoods", itying.SearchController{}.AddGoods)
		defaultRouters.GET("/search/updateGoods", itying.SearchController{}.UpdateGoods)
		defaultRouters.GET("/search/deleteGoods", itying.SearchController{}.DeleteGoods)
		defaultRouters.GET("/search/query", itying.SearchController{}.Query)
		defaultRouters.GET("/search/pagingQuery", itying.SearchController{}.PagingQuery)
		defaultRouters.GET("/search/filterQuery", itying.SearchController{}.FilterQuery)

	}
}
