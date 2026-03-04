package models

type GoodsTypeAttribute struct {
	Id        int    `json:"id"`
	CateId    int    `json:"cateId"`
	Title     string `json:"title"`
	AttrType  int    `json:"attr_type"`
	AttrValue string `json:"attr_value"`
	Status    int    `json:"status"`
	Sort      int    `json:"sort"`
	AddTime   int    `json:"addTime"`
}

func (GoodsTypeAttribute) TableName() string {
	return "goods_type_attribute"
}
