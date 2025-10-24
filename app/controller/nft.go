package controller

import (
	"gin-user-center/app/common"
	"gin-user-center/app/middleware"
	"gin-user-center/app/schema"
	"gin-user-center/app/service"

	"github.com/gin-gonic/gin"
)

/*批量铸造nft*/
func MintBookNft(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}
	var mintBookNft schema.MintBookNft
	if err := ctx.ValidateJSON(&mintBookNft); err != nil {
		ctx.Response(common.ERROR, "bookId parse wrong", nil)
		return
	}
	NftList, err := service.MintBookNft(mintBookNft.BookId)
	if err != nil {

	}
	ctx.Response(common.SUCCESS, "mintBookNft success!", NftList)
}
