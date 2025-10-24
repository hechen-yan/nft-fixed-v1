package controller

import (
	"gin-user-center/app/common"
	"gin-user-center/app/middleware"
	"gin-user-center/app/model"
	"gin-user-center/app/schema"
	"gin-user-center/app/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

/**增添书籍*/
func AddBook(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	var b schema.AddBookRequest
	if err := ctx.ValidateJSON(&b); err != nil {
		return
	}
	book := model.Book{

		BookName:    b.BookName,
		AuthorId:    b.AuthorId,
		Description: b.Description,
		NftTotal:    b.NTFAmount,
		CoverUrl:    b.CoverUrl,
	}
	if err := service.IsExis(book.BookName); err == nil {
		ctx.Response(common.ERROR, "book exists", nil)
	}
	book, err := service.CreateBook(book)
	if err != nil {
		ctx.Response(common.ERROR, err.Error(), nil)
		return
	}
	data := schema.AddBookResponse{
		BookId:   book.BookId,
		BookName: book.BookName,
	}

	ctx.Response(common.SUCCESS, nil, data)
}

/*修改书籍信息*/
func UpdateBookInfo(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	bookIdStr := ctx.Ctx.Param("id")
	bookId, err := strconv.Atoi(bookIdStr)
	if err != nil {
		ctx.Response(common.ERROR, "bookid parse wrong", nil)
		return
	}
	var b schema.UpdateBookInfoRequest
	if err := ctx.ValidateJSON(&b); err != nil {
		return
	}
	if err := service.IsExis(*b.BookName); err == nil {
		ctx.Response(common.ERROR, "book exists", nil)
	}
	updates := make(map[string]interface{})
	if b.BookName != nil {
		updates["book_name"] = *b.BookName
	}
	if b.AuthorId != nil {
		updates["auth_id"] = *b.AuthorId
	}
	if b.NftTotal != nil {
		updates["nft_total"] = *b.NftTotal
	}
	if b.Description != nil {
		updates["description"] = *b.Description
	}
	if err := service.UpdateBookInfo(updates, bookId); err != nil {
		ctx.Response(common.ERROR, "book update failure", nil)
	}

	data := schema.UpdateBookInfoResponse{
		BookId:    bookId,
		BookName:  b.BookName,
		NftTotal:  b.NftTotal,
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	ctx.Response(common.SUCCESS, nil, data)
}

/*删除书籍信息*/

func DeleteBook(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	bookIdStr := ctx.Ctx.Param("id")
	bookId, err := strconv.Atoi(bookIdStr)
	if err != nil {
		ctx.Response(common.ERROR, "bookid parse wrong", nil)
		return
	}
	if err := service.IsExisById(bookId); err != nil {
		ctx.Response(common.ERROR, "book doesnt exists", nil)
		return
	}
	if err := service.DeleteBook(bookId); err != nil {
		return
	}
	ctx.Response(common.SUCCESS, nil, nil)
}

/* 获取书籍列表*/
func GetBookList(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	var bookList schema.BookListRequest
	if err := ctx.ValidateJSON(&bookList); err != nil {
		return
	}
	books, err := service.GetBookList(bookList)
	if err != nil {
		ctx.Response(common.ERROR, "cant get booklist", nil)
		return
	}

	ctx.Response(common.SUCCESS, " booklist success", books)

}

/**获取书籍详情*/
func GetBookDetail(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	bookIdStr := ctx.Ctx.Param("id")
	bookId, err := strconv.Atoi(bookIdStr)
	if err != nil {
		ctx.Response(common.ERROR, "bookid parse wrong", nil)
		return
	}
	bookInfo, err := service.GetBookDetail(bookId)
	if err != nil {
		ctx.Response(common.ERROR, "", nil)
		return
	}
	data := schema.BookDetailResponse{
		BooKName:    bookInfo.BookName,
		Description: bookInfo.Description,
		NTFAmount:   bookInfo.NftTotal,
		CoverUrl:    bookInfo.CoverUrl,
	}
	ctx.Response(common.SUCCESS, nil, data)
}
