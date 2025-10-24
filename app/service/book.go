package service

import (
	"errors"
	"gin-user-center/app/common"
	"gin-user-center/app/database/mysql"
	"gin-user-center/app/model"
	"gin-user-center/app/schema"
)

/*根据书名检查书籍是否存在*/
func IsExis(bookName string) error {
	var b model.Book
	err := mysql.DB.Where("book_name=? ", bookName).First(&b).Error
	return err
}

/*根据Id检查书籍是否存在*/
func IsExisById(bookid int) error {
	var book model.Book
	err := mysql.DB.Where("book_id=?", bookid).First(&book).Error
	return err
}

/*添加书籍*/
func CreateBook(book model.Book) (model.Book, error) {
	if err := mysql.DB.Create(&book).Error; err != nil {
		logger.Error("CreateBook error:", err)
		return model.Book{}, errors.New(common.CREATE_ERROR)
	}
	return book, nil
}

/*修改书籍信息*/
func UpdateBookInfo(updates map[string]interface{}, bookId int) error {
	if len(updates) == 0 {
		return errors.New(common.NO_UPDATE)
	}
	result := mysql.DB.Model(model.Book{}).Where("book_id=?", bookId).Updates(updates)
	if result.Error != nil {
		return errors.New(common.UPDATE_FAILER)
	}
	return nil
}

/*删除书籍信息*/
//删除的是指定表用不能var一个空struct
func DeleteBook(bookId int) error {
	if err := mysql.DB.Where("book_id =?", bookId).Delete(&model.Book{}).Error; err != nil {
		return errors.New(common.DELETE_ERROR)
	}
	return nil
}

/*获取书籍列表*/
func GetBookList(req schema.BookListRequest) (*schema.BookListResponse, error) {
	var books []model.Book
	records := mysql.DB.Model(&model.Book{})
	if req.AuthorId != nil {
		records = records.Where("auth_id=?", *req.AuthorId)
	}
	if req.BookName != "" {
		records = records.Where("book_name LIKE ?", "%"+req.BookName+"%")
	}
	var total int
	records.Count(total)

	records.Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&books)
	var list []schema.Books
	for _, book := range books {
		list = append(list, schema.Books{
			BookName:    book.BookName,
			AuthorId:    book.AuthorId,
			Description: book.Description,
			NTFAmount:   book.NftTotal,
			CoverUrl:    book.CoverUrl,
			CreatedAt:   book.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &schema.BookListResponse{
		Total: total,
		Page:  req.Page,
		Size:  req.PageSize,
		List:  list,
	}, nil

}

/**获取书籍详情*/
func GetBookDetail(bookId int) (model.Book, error) {
	var book model.Book
	err := mysql.DB.Where("book_id=?", bookId).First(&book).Error
	if err != nil {

		return model.Book{}, errors.New(common.GET_DETAIL_ERROR)
	}
	return book, nil
}
