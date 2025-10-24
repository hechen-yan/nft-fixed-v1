package router

import (
	"gin-user-center/app/controller"

	"github.com/gin-gonic/gin"
)

func InitAuthRouter(group *gin.RouterGroup) {
	adminrouter := group.Group("/admin")
	// .Use(sessions.Sessions("mysession", store))
	router := adminrouter.Group("")

	{
		router.POST("/register", controller.Register)
		router.POST("/login", controller.Login)
		router.POST("/logout", controller.Logout)
	}
	bookGroup := adminrouter.Group("/book")
	{
		bookGroup.POST("", controller.AddBook)
		bookGroup.PUT("/:id", controller.UpdateBookInfo)
		bookGroup.DELETE("/:id", controller.DeleteBook)
		bookGroup.GET("", controller.GetBookList)
		bookGroup.GET("/:id", controller.GetBookDetail)
	}
	AuthorGroup := adminrouter.Group("/author")
	{
		AuthorGroup.POST("", controller.AddAuthor)
		AuthorGroup.DELETE("/:id", controller.DeleteAuthor)
		AuthorGroup.GET("/:id", controller.GetAuthorDetail)
		AuthorGroup.PUT("/:id", controller.UpdateAuthorInfo)

	}
	nftGroup := adminrouter.Group("/nft")
	{
		nftGroup.POST("/mint", controller.MintBookNft)
		nftGroup.POST("")
	}
}
