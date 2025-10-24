package schema

type AddBookRequest struct {
	BookName    string `form:"bookName" json:"bookName" binding:"required"`
	AuthorId    int    `form:"authorId" json:"authorId" binding:"required"`
	Description string `form:"description" json:"description"`
	NTFAmount   int    `form:"nftTotal" json:"nftTotal" binding:"required"`
	CoverUrl    string `form:"coverUrl" json:"coverUrl"`
}

type AddBookResponse struct {
	BookId   int    `json:"bookId"`
	BookName string `json:"bookName"`
}

type UpdateBookInfoRequest struct {
	BookName    *string `json:"bookName" binding:"omitempty"`
	AuthorId    *int    `json:"authorId" binding:"omitempty"`
	Description *string `json:"description" binding:"omitempty"`
	NftTotal    *int    `json:"nftTotal" binding:"omitempty"`
}

type UpdateBookInfoResponse struct {
	BookId      int     `json:"bookId"`
	BookName    *string `json:"bookName,omitempty"` // nil 则不返回
	AuthorId    *int    `json:"authorId,omitempty"`
	Description *string `json:"description,omitempty"`
	NftTotal    *int    `json:"nftTotal,omitempty"`
	UpdatedAt   string  `json:"updatedAt"`
}

type BookListRequest struct {
	Page     int    `json:"page" form:"page" binding:"omitempty,min=1"`                 // 页码
	PageSize int    `json:"pageSize" form:"pageSize" binding:"omitempty,min=1,max=100"` // 每页数量
	AuthorId *int   `json:"authorId" form:"authorId" binding:"omitempty"`               // 作者ID，可选
	BookName string `json:"bookName" form:"bookName" binding:"omitempty"`               // 书名模糊搜索，可选
}

type BookListResponse struct {
	Total int     `json:"total"` // 总记录数
	Page  int     `json:"page"`  // 当前页码
	Size  int     `json:"size"`  // 每页数量
	List  []Books `json:"list"`
}

type Books struct {
	BookName    string `form:"bookName" json:"bookName" binding:"required"`
	AuthorId    int    `form:"authorId" json:"authorId" binding:"required"`
	Description string `form:"description" json:"description"`
	NTFAmount   int    `form:"nftTotal" json:"nftTotal" binding:"required"`
	CoverUrl    string `form:"coverUrl" json:"coverUrl"`
	CreatedAt   string `form:"createdAt"json:"createdAt"`
}

type BookDetailResponse struct {
	BooKName    string `form:"bookName" json:"bookName" binding:"required"`
	Description string `form:"description" json:"description"`
	NTFAmount   int    `form:"nftTotal" json:"nftTotal" binding:"required"`
	CoverUrl    string `form:"coverUrl" json:"coverUrl"`
}
