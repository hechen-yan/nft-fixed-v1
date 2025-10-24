package service

import (
	"errors"
	"gin-user-center/app/common"
	"gin-user-center/app/database/mysql"
	"gin-user-center/app/model"
)

/**增添作者*/
func AddAuthor(author model.Author) (model.Author, error) {
	err := mysql.DB.Create(&author).Error
	if err != nil {
		logger.Error("CreateBook error:", err)
		return model.Author{}, errors.New(common.CREATE_AUTHOR_ERROR)
	}
	return author, nil

}

/**查询作者信息*/

/*更改作者信息*/

/**删除作者*/
func DeleteAuthor(authorId int) error {
	if err := mysql.DB.Where("auth_id =?", authorId).Delete(&model.Author{}).Error; err != nil {
		return errors.New(common.DELETE_AUTHOR_ERROR)
	}
	return nil

}
