// Author: Lutong.li
package dao

import "time"

//type User struct {
//	ID    int64     `gorm:"column:id;primaryKey;autoIncrement"`
//	Name  string    `gorm:"column:name;type:varchar(20);not null"`
//	Ctime time.Time `gorm:"column:ctime;autoCreateTime"`
//	Utime time.Time `gorm:"column:utime;autoUpdateTime"`
//}
//
//func (User) TableName() string { return "t_user" }
//
//type Sku struct {
//	ID    int64     `gorm:"column:id;primaryKey;autoIncrement"`
//	Name  string    `gorm:"column:name;type:varchar(64);not null"`
//	Price int       `gorm:"column:price"`          // 单位：分
//	Num   int       `gorm:"column:num"`
//	Ctime time.Time `gorm:"column:ctime;autoCreateTime"`
//	Utime time.Time `gorm:"column:utime;autoUpdateTime"`
//}
//
//func (Sku) TableName() string { return "t_sku" }

type Order struct {
	ID      int64     `gorm:"column:id;primaryKey;autoIncrement"`
	OrderID string    `gorm:"column:order_id;type:varchar(255);not null;uniqueIndex:order_pk2"`
	Ctime   time.Time `gorm:"column:ctime;autoCreateTime"`
	Utime   time.Time `gorm:"column:utime;autoUpdateTime"`
	SkuID   int64     `gorm:"column:sku_id;not null;index:idx_sku_id"`
	Num     int       `gorm:"column:num;not null"`
	Price   int       `gorm:"column:price;not null"` // 单位：分
	UID     int64     `gorm:"column:uid;not null;index:idx_uid"`
}

func (Order) TableName() string { return "t_order" }
