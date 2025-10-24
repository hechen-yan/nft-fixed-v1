# Database Tables Schema

## User (用户表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| user_id | int | 主键 |
| user_name | string | 用户名 |
| email | string | 邮箱 |
| wallet_address | string | 钱包地址 |
| created_at | datetime | 创建时间 |

## Author (作者表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| auth_id | int | 主键 |
| name | string | 姓名 |
| email | string | 邮箱 |
| bio | text | 个人简介 |
| wallet_address | string | 钱包地址 |
| created_at | datetime | 创建时间 |

## Book (书籍表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| book_id | int | 主键 |
| book_Name | string | 书名 |
| auth_id | int | 作者ID |
| description | text | 书籍简介 |
| cover_url | string | 封面链接 |
| nft_total | int | NFT总份数 |
| created_at | datetime | 创建时间 |

## Asset (用户资产表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| asset_id | int | 主键 |
| user_id | int | 用户ID |
| bnb_balance | decimal(18,6) | BNB余额 |
| usdt_balance | decimal(18,6) | USDT余额 |
| updated_at | datetime | 更新时间 |

## Bill (用户流水表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| bill_id | int | 主键 |
| user_id | int | 用户ID |
| amount | decimal(18,6) | 金额(正数为收入，负数为支出) |
| type | tinyint | 类型(1充值, 2提现, 3购买NFT, 4出售NFT) |
| balance | decimal(18,6) | 操作后余额 |
| remark | varchar(200) | 描述信息 |
| created_at | datetime | 创建时间 |

## NFT (NFT表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| nft_id | int | 主键 |
| book_id | int | 书籍ID |
| user_id | int | 当前持有者用户ID |
| price | decimal(18,6) | NFT价格 |
| status | tinyint | 状态(0未上架, 1已上架) |
| token_id | string | 区块链Token ID |
|token_address|string|token地址|
| created_at | datetime | 创建时间 |

## Order (订单表)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| order_id | int | 主键 |
| nft_id | int | NFT标识 |
| price | decimal(18,6) | 交易价格 |
| seller_id | int | 卖家ID |
| buyer_id | int | 买家ID |
| created_at | datetime | 创建时间 |