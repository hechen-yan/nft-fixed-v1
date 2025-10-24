package model

type Book struct {
	BookId      int       `json:"bookId" gorm:"column:book_id;primaryKey;autoIncrement;comment:'书籍ID'"`
	BookName    string    `json:"bookName" gorm:"column:book_name;size:200;not null;index;comment:'书名'"`
	AuthorId    int       `json:"authorId" gorm:"column:auth_id;not null;index;comment:'作者ID'"`
	Description string    `json:"description" gorm:"column:description;type:text;comment:'书籍简介'"`
	CoverUrl    string    `json:"coverUrl" gorm:"column:cover_url;size:500;comment:'封面链接'"`
	NftTotal    int       `json:"nftTotal" gorm:"column:nft_total;default:5000;comment:'NFT总份数'"`
	CreatedAt   LocalTime `json:"createdAt" gorm:"column:created_at;autoCreateTime;comment:'创建时间'"`
}
