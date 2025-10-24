package schema

type MintBookNft struct {
	BookId int `json:"bookId" binding:"required"`
}

type BatchListResponse struct {
	NFT []map[string]interface{} `json:"ntfs" binding:"required"`
}
