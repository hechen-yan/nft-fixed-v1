package controller

import (
	"gin-user-center/app/common"
	"gin-user-center/app/middleware"
	"gin-user-center/app/model"
	"gin-user-center/app/schema"
	"gin-user-center/app/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

/**增添作者*/
func AddAuthor(c *gin.Context) {

	ctx := middleware.Context{Ctx: c}
	var author schema.AddAuthor
	if err := ctx.ValidateJSON(&author); err != nil {
		return
	}
	auth := model.Author{
		AuthId:        author.AuthorId,
		Name:          author.AuthorName,
		Email:         author.Email,
		Bio:           author.Bio,
		WalletAddress: author.WalletAddress,
	}

	auth, err := service.AddAuthor(auth)
	if err != nil {
		ctx.Response(common.ERROR, err.Error(), nil)
		return
	}

	ctx.Response(common.SUCCESS, nil, auth)
}

/**查询作者信息*/
func GetAuthorDetail(c *gin.Context) {}

/*更改作者信息*/
func UpdateAuthorInfo(c *gin.Context) {}

/**删除作者*/
func DeleteAuthor(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	AuthorIdStr := ctx.Ctx.Param("id")
	AuthorId, err := strconv.Atoi(AuthorIdStr)
	if err != nil {
		ctx.Response(common.ERROR, "authorid parse wrong", nil)
		return
	}
	//	if err := service.IsExisById(AuthorId); err != nil {
	//		ctx.Response(common.ERROR, "author doesnt exists", nil)
	//		return
	//	}
	if err := service.DeleteBook(AuthorId); err != nil {
		return
	}
	ctx.Response(common.SUCCESS, nil, nil)

}
