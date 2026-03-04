package models

type Cart struct {
	Id           int
	Title        string
	Price        float64
	GoodsVersion string
	Uid          int
	Num          int
	GoodsGift    string
	GoodsFitting string
	GoodsColor   string
	GoodsImg     string
	GoodsAttr    string
	Checked      bool
}

//	func (Cart) TableName() string {
//		return "cart"
//	}
//
// 查询当前的结构体中是否存在数据
func HasCartDate(cartList []Cart, currentData Cart) bool {
	for i := 0; i < len(cartList); i++ {
		if cartList[i].Id == currentData.Id && cartList[i].GoodsColor == currentData.GoodsColor && cartList[i].GoodsAttr == currentData.GoodsAttr {
			return true
		}
	}
	return false
}
