package models

type UserInfo struct {
	Id      int
	Name    string
	Age     int
	Email   string
	AddTime int
}

// 定义操作的表为userinfo表
func (UserInfo) TableName() string {
	return "userinfo"
}
