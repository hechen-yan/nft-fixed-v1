package table

import (
	"gin-user-center/app/common"
	"gin-user-center/app/database/mysql"
	"gin-user-center/app/model"
)

var logger = common.Logger

func Init() {
	db := mysql.DB
	db.AutoMigrate(&model.Adminstrator{})
	db.AutoMigrate(&model.Book{})
	db.AutoMigrate(&model.Author{})
	db.AutoMigrate(&model.NFT{})

	//db.AutoMigrate().DropTable(&model.Book{}, &model.Author{}, &model.Adminstrator{})
	//db.AutoMigrate(&model.Adminstrator{}, &model.Book{}, &model.Author{}, &model.NFT{})

	logger.Info("AutoMigrate tables success.")
}
