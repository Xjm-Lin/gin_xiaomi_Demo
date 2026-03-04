package itying

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CartController struct {
	BaseController
}

func (con CartController) Get(c *gin.Context) {
	//获取购物车数据，显示购物车数据
	cartList := []models.Cart{}
	models.Cookie.Get(c, "cartList", &cartList)
	//fmt.Println(cartList) //打印购物车中的商品内容
	//加入购物车的商品价格总计
	var allPrice float64

	for i := 0; i < len(cartList); i++ {
		//如果该商品选中的话，才进行价格总计的操作
		if cartList[i].Checked {
			allPrice += cartList[i].Price * float64(cartList[i].Num)
		}

	}

	tpl := "itying/cart/cart.html"
	con.Render(c, tpl, gin.H{
		"cartList": cartList,
		"allPrice": allPrice,
	})
}

func (con CartController) AddCart(c *gin.Context) {
	//获取购物数据，放入结构体中
	goodsId, err := models.Int(c.Query("goods_id"))
	colorId, _ := models.Int(c.Query("color_id"))
	if err != nil {
		//如果商品id获取错误的话，则直接跳转到首页
		c.Redirect(302, "/")
	}

	//根据商品id查找对应的商品数据
	goods := models.Goods{}
	goodsColor := models.GoodsColor{}

	//在数据库中进行查找
	models.DB.Where("id=?", goodsId).Find(&goods)
	models.DB.Where("id=?", colorId).Find(&goodsColor)

	currentData := models.Cart{
		Id:           goodsId,
		Title:        goods.Title,
		Price:        goods.Price,
		GoodsVersion: goods.GoodsVersion,
		Num:          1,
		GoodsColor:   goodsColor.ColorName,
		GoodsImg:     goods.GoodsImg,
		GoodsGift:    goods.GoodsGift, /*赠品*/
		GoodsAttr:    "",              //根据自己的需求拓展
		Checked:      true,            /*默认选中*/
	}

	//判断购物车中是否有数据（cookie）
	cartList := []models.Cart{}
	models.Cookie.Get(c, "cartList", &cartList)
	if len(cartList) > 0 {
		//表示cookie中有购物车数据
		//判断当前数据是否存在在购物车中
		if models.HasCartDate(cartList, currentData) {
			//表示当前数据存在购物车中
			for i := 0; i < len(cartList); i++ {
				if cartList[i].Id == currentData.Id && cartList[i].GoodsColor == currentData.GoodsColor && cartList[i].GoodsAttr == currentData.GoodsAttr {
					//如果数据存在购物车中的话，则将购物车中的该商品数量+1
					cartList[i].Num = cartList[i].Num + 1
				}
			}
		} else {
			//表示当前数据在购物车中不存在
			cartList = append(cartList, currentData)
		}
		models.Cookie.Set(c, "cartList", cartList)

	} else {
		cartList = append(cartList, currentData)
		//表示没有购物车数据，并且设置数据
		models.Cookie.Set(c, "cartList", cartList)
	}

	c.Redirect(302, "/cart/successTip?goods_id="+models.String(goodsId))
}

// 将商品添加到购物车之后，显示添加成功提示并显示商品的部分信息
func (con CartController) AddCartSuccess(c *gin.Context) {
	//获取商品id并查询对应的商品数据
	goodsId, err := models.Int(c.Query("goods_id"))
	if err != nil {
		c.Redirect(302, "/")
	}

	goods := models.Goods{}
	models.DB.Where("id=?", goodsId).Find(&goods)

	tpl := "itying/cart/addcart_success.html"
	con.Render(c, tpl, gin.H{
		"goods": goods,
	})
}

// 增加购物车的数量
func (con CartController) IncCart(c *gin.Context) {
	goodsId, err := models.Int(c.Query("goods_id"))
	goodsColor := c.Query("goods_color")
	goodsAttr := ""

	var allPrice float64     //购物车中商品的总价
	var currentPrice float64 //购物车中商品的小计的价格
	var num int              //购物车中商品的数量

	var response gin.H
	if err != nil {
		response = gin.H{
			"success": false,
			"message": "传入的参数错误",
		}
	} else {
		//查询cookie中的购物车商品数据
		cartList := []models.Cart{}
		models.Cookie.Get(c, "cartList", &cartList)
		if len(cartList) > 0 {
			//更新cookie购物车中存储的商品数据
			for i := 0; i < len(cartList); i++ {
				if cartList[i].Id == goodsId && cartList[i].GoodsColor == goodsColor && cartList[i].GoodsAttr == goodsAttr {
					cartList[i].Num = cartList[i].Num + 1
					currentPrice = float64(cartList[i].Num) * cartList[i].Price
					num = cartList[i].Num
				}
				if cartList[i].Checked {
					allPrice += float64(cartList[i].Num) * cartList[i].Price
				}
			}

			//更新完之后，将购物车中的商品数据重新写入到cookie中
			models.Cookie.Set(c, "cartList", cartList)
			//更新返回前端的json
			response = gin.H{
				"success":      true,
				"message":      "数据更新成功",
				"allPrice":     allPrice,
				"num":          num,
				"currentPrice": currentPrice,
			}

		} else {
			response = gin.H{
				"success": false,
				"message": "传入的参数错误",
			}
		}

	}
	//返回数据到前端页面
	c.JSON(http.StatusOK, response)
}

// 减少购物车的数量
func (con CartController) DecCart(c *gin.Context) {
	goodsId, err := models.Int(c.Query("goods_id"))
	goodsColor := c.Query("goods_color")
	goodsAttr := ""

	var allPrice float64     //购物车中商品的总价
	var currentPrice float64 //购物车中商品的小计的价格
	var num int              //购物车中商品的数量

	var response gin.H
	if err != nil {
		response = gin.H{
			"success": false,
			"message": "传入的参数错误",
		}
	} else {
		//查询cookie中的购物车商品数据
		cartList := []models.Cart{}
		models.Cookie.Get(c, "cartList", &cartList)
		if len(cartList) > 0 {
			//更新cookie购物车中存储的商品数据
			for i := 0; i < len(cartList); i++ {
				if cartList[i].Id == goodsId && cartList[i].GoodsColor == goodsColor && cartList[i].GoodsAttr == goodsAttr {
					if cartList[i].Num > 1 {
						cartList[i].Num = cartList[i].Num - 1
					}
					currentPrice = float64(cartList[i].Num) * cartList[i].Price
					num = cartList[i].Num
				}
				if cartList[i].Checked {
					allPrice += float64(cartList[i].Num) * cartList[i].Price
				}
			}

			//更新完之后，将购物车中的商品数据重新写入到cookie中
			models.Cookie.Set(c, "cartList", cartList)
			//更新返回前端的json
			response = gin.H{
				"success":      true,
				"message":      "数据更新成功",
				"allPrice":     allPrice,
				"num":          num,
				"currentPrice": currentPrice,
			}

		} else {
			response = gin.H{
				"success": false,
				"message": "传入的参数错误",
			}
		}

	}
	//返回数据到前端页面
	c.JSON(http.StatusOK, response)
}

// 改变数据状态
func (con CartController) ChangeOneCart(c *gin.Context) {
	goodsId, err := models.Int(c.Query("goods_id"))
	goodsColor := c.Query("goods_color")
	goodsAttr := ""

	var allPrice float64 //购物车中商品的总价

	var response gin.H
	if err != nil {
		response = gin.H{
			"success": false,
			"message": "传入的参数错误",
		}
	} else {
		//查询cookie中的购物车商品数据
		cartList := []models.Cart{}
		models.Cookie.Get(c, "cartList", &cartList)
		if len(cartList) > 0 {
			//更新cookie购物车中存储的商品数据
			for i := 0; i < len(cartList); i++ {
				if cartList[i].Id == goodsId && cartList[i].GoodsColor == goodsColor && cartList[i].GoodsAttr == goodsAttr {
					cartList[i].Checked = !cartList[i].Checked
				}
				if cartList[i].Checked {
					allPrice += float64(cartList[i].Num) * cartList[i].Price
				}
			}

			//更新完之后，将购物车中的商品数据重新写入到cookie中
			models.Cookie.Set(c, "cartList", cartList)
			//更新返回前端的json
			response = gin.H{
				"success":  true,
				"message":  "数据更新成功",
				"allPrice": allPrice,
			}

		} else {
			response = gin.H{
				"success": false,
				"message": "传入的参数错误",
			}
		}

	}
	//返回数据到前端页面
	c.JSON(http.StatusOK, response)
}

// 全选反选
func (con CartController) ChangeAllCart(c *gin.Context) {
	flag, err := models.Int(c.Query("flag"))
	var allPrice float64 //购物车中商品的总价

	var response gin.H
	if err != nil {
		response = gin.H{
			"success": false,
			"message": "传入的参数错误",
		}
	} else {
		//查询cookie中的购物车商品数据
		cartList := []models.Cart{}
		models.Cookie.Get(c, "cartList", &cartList)
		if len(cartList) > 0 {
			//更新cookie购物车中存储的商品数据
			for i := 0; i < len(cartList); i++ {
				if flag == 1 {
					cartList[i].Checked = true //将所有的商品的checked属性修改为true
				} else {
					cartList[i].Checked = false //将所有的商品的checked属性修改为false
				}
				//计算选中商品的总价
				if cartList[i].Checked {
					allPrice += float64(cartList[i].Num) * cartList[i].Price
				}
			}
			//更新完之后，将购物车中的商品数据重新写入到cookie中
			models.Cookie.Set(c, "cartList", cartList)
			//更新返回前端的json
			response = gin.H{
				"success":  true,
				"message":  "数据更新成功",
				"allPrice": allPrice,
			}

		} else {
			response = gin.H{
				"success": false,
				"message": "传入的参数错误",
			}
		}

	}
	//返回数据到前端页面
	c.JSON(http.StatusOK, response)
}

// 删除购物车数据
func (con CartController) DelCart(c *gin.Context) {
	goodsId, _ := models.Int(c.Query("goods_id"))
	goodsColor := c.Query("goods_color")
	goodsAttr := ""
	//fmt.Println("删除商品的id", goodsId, goodsColor)

	cartList := []models.Cart{}
	models.Cookie.Get(c, "cartList", &cartList)
	//fmt.Println(cartList) //打印购物车中的商品内容

	for i := 0; i < len(cartList); i++ {
		if cartList[i].Id == goodsId && cartList[i].GoodsColor == goodsColor && cartList[i].GoodsAttr == goodsAttr {
			//使用切片拼接的方式删除切片数据
			// 将cartList[i]前面的数据和后面的数据拼接再一起,因为将切片前后的数据重新拼接成一个新的切片
			// cartList[i]的数据就被删除了
			cartList = append(cartList[:i], cartList[(i+1):]...)

		}
	}
	//重新拼接切片删除数据之后，再重新将数据保存到cookie中
	models.Cookie.Set(c, "cartList", cartList)

	c.Redirect(302, "/cart") //状态码301、302都表示成功
}
