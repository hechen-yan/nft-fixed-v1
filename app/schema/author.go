package schema

type AddAuthor struct {
	AuthorId      int    `form:"authorId" json:"authorId" binding:"required"`
	AuthorName    string `form:"authorName" json:"authorName" binding:"required"`
	Email         string `form:"authorEmail" json:"authorEmail" binding:"omitempty"`
	Bio           string `form:"authorBio" json:"authorBio" binding:"omitempty"`        // 个人简介（可选）
	WalletAddress string `form:"walletAddress" json:"walletAddress" binding:"required"` // 钱包地址（可选）
}
