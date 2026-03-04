package models

type GoodsColor struct {
	Id         int
	ColorName  string
	ColorValue string
	Status     int
	Checked    bool `gorm:"-"` //在数据库中忽略这个字段
}

func (GoodsColor) TableName() string {
	return "goods_color"
}
