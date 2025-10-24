package model

// Author 数据结构
type Author struct {
	AuthId        int       `json:"authId" gorm:"column:auth_id;primaryKey;autoIncrement;comment:'作者ID'"`
	Name          string    `json:"name" gorm:"column:name;size:100;not null;comment:'姓名'"`
	Email         string    `json:"email" gorm:"column:email;size:200;uniqueIndex;comment:'邮箱'"`
	Bio           string    `json:"bio" gorm:"column:bio;type:text;comment:'个人简介'"`
	WalletAddress string    `json:"walletAddress" gorm:"column:wallet_address;size:200;comment:'钱包地址'"`
	CreatedAt     LocalTime `json:"createdAt" gorm:"column:created_at;autoCreateTime;comment:'创建时间'"`
}
