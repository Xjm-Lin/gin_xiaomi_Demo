package models

type Goods struct {
	Id            int
	Title         string
	SubTitle      string
	GoodsSn       string
	CateId        int
	ClickCount    int
	GoodsNumber   int
	Price         float64
	MarketPrice   float64
	RelationGoods string
	GoodsAttr     string
	GoodsVersion  string
	GoodsImg      string
	GoodsGift     string
	GoodsFitting  string
	GoodsColor    string
	GoodsKeywords string
	GoodsDesc     string
	GoodsContent  string
	IsDelete      int
	IsHot         int
	IsBest        int
	IsNew         int
	GoodsTypeId   int
	Sort          int
	Status        int
	AddTime       int
}

func (Goods) TableName() string {
	return "goods"
}

//封装一个根据商品分类获取商品数据的方法

func GetGoodsByCategory(cateId int, goodsType string, limitNum int) []Goods {

	//判断获取到的商品分类是否为顶级分类
	// 如果不是顶级分类的话，则还需要获取该分类下的所有子分类的商品数据
	goodsCate := GoodsCate{Id: cateId}
	DB.Find(&goodsCate)
	var tempSlice []int //用于存储获取到的所有子分类的id的切片

	//如果获取到的商品分类的Pid=0的话，则表示该分类是顶级分类
	if goodsCate.Pid == 0 {

		//查询顶级商品分类下面的所有的子分类，并将所有子分类的id放入到切片中
		goodsCateList := []GoodsCate{}
		DB.Where("pid=?", goodsCate.Id).Find(&goodsCateList)
		//循环将子类分的id追加到切片中
		for i := 0; i < len(goodsCateList); i++ {
			tempSlice = append(tempSlice, goodsCateList[i].Id)
		}

	}

	//如果不是顶级分类的话，则获取该分类下的商品数据
	tempSlice = append(tempSlice, cateId)

	//查询商品数据
	goodsList := []Goods{}

	where := "cate_id in ?" //设置where条件:根据商品分类获取对应的商品数据

	//判断获取的商品是否为热门商品
	switch goodsType {
	case "hot":
		where += "AND is_hot=1"

	case "best":
		where += "AND is_best=1"
	case "new":
		where += "AND is_new=1"
	default:
		break
	}

	DB.Where(where, tempSlice).Limit(limitNum).Order("sort desc").Find(&goodsList)

	return goodsList

}
