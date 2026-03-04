package itying

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type BuyController struct {
	BaseController
}

// 结算界面
func (con BuyController) Checkout(c *gin.Context) {
	//从cookie中获取购物车中的商品数据
	cartList := []models.Cart{}
	models.Cookie.Get(c, "cartList", &cartList)

	orderList := []models.Cart{} //用于保存购物车中保存的数据
	var allPrice float64         //保存商品的总价
	var allNum int               //保存商品的数量

	//循环遍历切片，将商品的总结计算出来，并且把购物车中选中的商品加入到orderList切片中
	for i := 0; i < len(cartList); i++ {
		if cartList[i].Checked {
			allPrice += cartList[i].Price * float64(cartList[i].Num)
			orderList = append(orderList, cartList[i])
			allNum += cartList[i].Num
		}
	}

	//2、获取所有用户的收货地址
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)
	addressList := []models.Address{}
	models.DB.Where("uid=?", user.Id).Order("id desc").Find(&addressList)

	//3、生成签名，用于防止重复提交订单
	orderSign := models.Md5(models.GetRandomNum())
	session := sessions.Default(c)
	session.Set("orderSign", orderSign)
	session.Save()

	//4、如果结算界面的购物车中没有数据的话，则跳转到首页
	if len(orderList) == 0 {
		c.Redirect(302, "/")
		return
	}

	con.Render(c, "itying/buy/checkout.html", gin.H{
		"orderList":   orderList,
		"allPrice":    allPrice,
		"allNum":      allNum,
		"addressList": addressList,
		"orderSign":   orderSign,
	})
}

/*
购物车中提交订单执行结算

	1、获取用户信息以及用户的收货地址信息
	2、获取购买商品的信息
	3、把订单信息放到订单表中，商品信息放商品表中
	4、删除购物车中选中的数据
	5、跳转到支付页面进行支付
*/
func (con BuyController) DoCheckout(c *gin.Context) {

	//0、使用session存储和获取的方式，防止重复提交订单
	orderSignClient := c.PostForm("orderSign") //获取前端页面保存的签名信息，用于防止重复提交订单

	session := sessions.Default(c)
	orderSignSession := session.Get("orderSign")
	orderSignServer, ok := orderSignSession.(string)
	if !ok {
		c.Redirect(302, "/")
		return
	}
	if orderSignClient != orderSignServer {
		c.Redirect(302, "/")
		return
	}

	//校验通过之后，删除session
	session.Delete("orderSign")
	session.Save()

	//1、获取用户信息以及用户的收货地址信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)
	//获取用户的收货地址信息
	addressResult := []models.Address{}
	models.DB.Where("uid=? AND default_address=1", user.Id).Find(&addressResult)
	//如果没有默认的收货地址的话，点击支付的时候跳转回到当前的页面
	if len(addressResult) == 0 {
		c.Redirect(302, "/buy/checkout")
		return
	}

	//2、获取购买商品的信息
	cartList := []models.Cart{}
	models.Cookie.Get(c, "cartList", &cartList)

	orderList := []models.Cart{} //用于保存购物车中保存的数据
	var allPrice float64         //保存商品的总价
	//循环遍历切片，把购物车中选中的商品加入到orderList切片中
	for i := 0; i < len(cartList); i++ {
		if cartList[i].Checked {
			allPrice += cartList[i].Price * float64(cartList[i].Num)
			orderList = append(orderList, cartList[i])
		}
	}

	// 3、把订单信息放到订单表中，商品信息放商品表中
	order := models.Order{
		OrderId:     models.GetOrderId(),
		Uid:         user.Id,
		AllPrice:    allPrice,
		Phone:       addressResult[0].Phone,
		Name:        addressResult[0].Name,
		Address:     addressResult[0].Address,
		PayStatus:   0,
		PayType:     0,
		OrderStatus: 0,
		AddTime:     int(models.GetUnix()),
	}
	err := models.DB.Create(&order).Error

	if err == nil {
		//循环遍历orderList切片，将订单中的商品信息放商品表中
		for i := 0; i < len(orderList); i++ {
			orderItem := models.OrderItem{
				OrderId:      order.Id,
				Uid:          user.Id,
				ProductTitle: orderList[i].Title,
				ProductId:    orderList[i].Id,
				ProductImg:   orderList[i].GoodsImg,
				ProductPrice: orderList[i].Price,
				ProductNum:   orderList[i].Num,
				GoodsVersion: orderList[i].GoodsVersion,
				GoodsColor:   orderList[i].GoodsColor,
				AddTime:      int(models.GetUnix()),
			}
			models.DB.Create(&orderItem)
		}
	}

	// 4、删除购物车中选中的数据
	noSelectCartList := []models.Cart{} //用于保存购物车中为选中的商品数据
	for i := 0; i < len(cartList); i++ {
		//如果购物车中的商品没有选中的话，将数据添加到noSelectCartList切片中
		if !cartList[i].Checked {
			noSelectCartList = append(noSelectCartList, cartList[i])
		}
	}
	//重新写入cookie,将cookie中的数据进行更新
	models.Cookie.Set(c, "cartList", noSelectCartList)

	//跳转页面到支付界面
	c.Redirect(302, "/buy/pay?orderId="+models.String(order.Id))
}

// 支付操作
func (con BuyController) Pay(c *gin.Context) {
	//1、获取订单ID
	orderId, err := models.Int(c.Query("orderId"))
	if err != nil {
		c.Redirect(302, "/")
		return
	}
	//2、获取用户信息和订单信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	order := models.Order{}
	models.DB.Where("id=?", orderId).Find(&order)

	//校验，如果订单表中的用户ID和当前用户的ID不一致，则跳转页面
	if order.Uid != user.Id {
		c.Redirect(302, "/")
		return
	}
	//3、获取订单中的商品信息
	orderItems := []models.OrderItem{}
	models.DB.Where("order_id=? AND uid=?", order.Id, user.Id).Find(&orderItems)

	var allPrice float64
	//计算商品的价格
	for i := 0; i < len(orderItems); i++ {
		allPrice += orderItems[i].ProductPrice
	}

	//渲染页面
	con.Render(c, "itying/buy/pay.html", gin.H{
		"orderItems": orderItems,
		"allPrice":   allPrice,
		"order":      order,
	})
}

// 查看订单的状态，是不是已支付
func (con BuyController) OrderPayStatus(c *gin.Context) {
	//1、获取传入的订单信息Id
	id, err := models.Int(c.Query("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "传入的参数错误",
		})
		return
	}
	//2、获取用户信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)
	//3、获取订单信息
	order := models.Order{}
	models.DB.Where("id=?", id).Find(&order)
	//4、判断该订单的用户ID和当前用户的ID是否相同
	if user.Id != order.Uid {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "非法请求",
		})
		return
	}
	//5、判断订单的支付状态是否为已经支付
	if order.PayStatus == 1 && order.OrderStatus == 1 {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "支付成功",
		})
		return
	} else {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "支付失败",
		})
		return
	}
}
