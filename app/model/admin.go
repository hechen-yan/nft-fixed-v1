package model

import (
	"gin-user-center/app/database/mysql"
)

type Adminstrator struct {
	AdminstratorId int       `json:"adminstratorId" gorm:"primary_key;auto_increment" description:"管理员id"`
	Phone          string    `json:"phone" gorm:"size:32;unique_index;not null" description:"手机号"`
	Name           string    `json:"name" gorm:"size:32;not null" description:"管理员名"`
	Password       string    `json:"password" gorm:"type:char(32);not null" description:"密码"`
	Salt           string    `json:"sale" gorm:"type:char(16);not null" description:"密码salt"`
	CreatedAt      LocalTime `json:"createdAt" description:"创建时间"`
	UpdatedAt      LocalTime `json:"ureatedAt" description:"更新时间"`
	Invalid        string    `json:"invalid" gorm:"type:char(1);default:'N';not null" description:"是否有效"`
}

// 是否存在
func IsExist(phone string) bool {
	var adminstrator Adminstrator
	noExist := mysql.DB.Where("phone = ?", phone).First(&adminstrator).RecordNotFound()
	return !noExist
}
