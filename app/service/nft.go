package service

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"gin-user-center/app/common"
	"gin-user-center/app/database/mysql"

	"gin-user-center/app/model"
	"gin-user-center/app/schema"
	"math/rand"
	"time"
)

/**批量铸币**/
func MintBookNft(bookID int) (schema.BatchListResponse, error) {
	if bookID <= 0 {
		return schema.BatchListResponse{}, errors.New(common.INVALID_BOOKID)
	}

	// 查询图书信息
	var book model.Book
	if err := mysql.DB.Model(&model.Book{}).Where("book_id = ?", bookID).First(&book).Error; err != nil {
		return schema.BatchListResponse{}, errors.New(common.NO_BOOK_ID)
	}

	// 生成 NFT 结构体列表（内存中，不操作数据库）
	nftStructList := GenerateBatchNft(bookID, book.NftTotal)

	//  开始事务
	tx := mysql.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			logger.Error("error:", r)
			tx.Rollback()
		}
	}()

	// 分批插入数据库
	batchSize := 500
	for i := 0; i < len(nftStructList); i += batchSize {
		end := i + batchSize
		if end > len(nftStructList) {
			end = len(nftStructList)
		}
		batch := nftStructList[i:end]

		if err := tx.Create(&batch).Error; err != nil {
			tx.Rollback()
			logger.Error("Failed to create NFT batch:", err)
			return schema.BatchListResponse{}, errors.New(common.NFT_CREATE_FAIL)
		}

		logger.Info(fmt.Sprintf("Created NFT batch %d-%d for book %d", i+1, end, bookID))
	}

	//  提交事务
	if err := tx.Commit().Error; err != nil {
		logger.Error("Transaction commit failed:", err)
		return schema.BatchListResponse{}, err
	}

	//  构造返回结果，保证 NFTId 已经被填充
	nftList := make([]map[string]interface{}, len(nftStructList))
	for i, nft := range nftStructList {
		nftList[i] = map[string]interface{}{
			"nft_id":        nft.NFTId,
			"book_id":       nft.BookId,
			"user_id":       nft.UserId,
			"price":         0,
			"status":        nft.Status,
			"token_address": nft.TokenAddress,
		}
	}

	logger.Info(fmt.Sprintf("Successfully minted %d NFTs for book %d", book.NftTotal, bookID))
	return schema.BatchListResponse{NFT: nftList}, nil
}

// GenerateBatchNft 只生成内存 NFT 列表，不操作数据库
func GenerateBatchNft(bookID int, NftTotal int) []model.NFT {
	nftStructList := make([]model.NFT, NftTotal)
	for i := 0; i < NftTotal; i++ {
		data := fmt.Sprintf("%d-%d-%d-%d", i+1, bookID, time.Now().UnixNano(), rand.Intn(10000))
		dataEnc := md5.Sum([]byte(data))
		tokenAddress := hex.EncodeToString(dataEnc[:])

		nftStructList[i] = model.NFT{
			NFTId:        i + 1,
			BookId:       bookID,
			TokenAddress: tokenAddress,
			Status:       0,
		}
	}

	return nftStructList
}
