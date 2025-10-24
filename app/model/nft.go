package model

type NFT struct {
	NFTId  int `json:"nft_id" gorm:"column:nft_id;primaryKey;autoIncrement;comment:'主键'"`
	BookId int `json:"book_id" gorm:"column:book_id;not null;comment:'书籍ID'"`
	UserId int `json:"user_id" gorm:"column:user_id;comment:'当前持有者用户ID'"`
	//	Price  float64 `json:"price" gorm:"column:price;type:decimal(18,6);default:null;comment:'NFT价格'"`
	Status int `json:"status" gorm:"column:status;default:0;comment:'状态(0未上架,1已上架)'"`
	//TokenId      string    `json:"token_id" gorm:"column:token_id;size:100;comment:'区块链Token ID'"`
	TokenAddress string `json:"token_address" gorm:"column:token_address;size:100;comment:'token地址'"`
	//CreatedAt    LocalTime `json:"created_at" gorm:"column:created_at;autoCreateTime;comment:'创建时间'"`
}
