package model

import (
	"errors"
	"fmt"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"

	"gorm.io/gorm"
)

// ProductOrder 商品订单模型
type ProductOrder struct {
	Id             int     `json:"id"`
	ProductId      int     `json:"product_id" gorm:"index"`                       // 商品ID
	ProductName    string  `json:"product_name" gorm:"type:varchar(50)"`          // 商品名称（冗余存储，防止商品被删除）
	ProductQuota   int     `json:"product_quota"`                                 // 商品额度（冗余存储）
	Price          float64 `json:"price"`                                         // 价格
	TradeNo        string  `json:"trade_no" gorm:"unique;type:varchar(255);index"` // 交易号
	PaymentMethod  string  `json:"payment_method" gorm:"type:varchar(50)"`        // 支付方式
	Status         string  `json:"status" gorm:"type:varchar(20);index"`          // 订单状态：pending, success, failed
	RedemptionCode string  `json:"redemption_code" gorm:"type:varchar(255)"`      // 生成的兑换码
	CreateTime     int64   `json:"create_time" gorm:"bigint"`                     // 创建时间
	CompleteTime   int64   `json:"complete_time" gorm:"bigint"`                   // 完成时间
	Email          string  `json:"email" gorm:"type:varchar(100);index"`          // 购买者邮箱
	ContactInfo    string  `json:"contact_info" gorm:"type:varchar(255)"`         // 联系信息
	ExpireDays     int     `json:"expire_days"`                                   // 兑换码有效期（天）
}

// Insert 插入订单
func (order *ProductOrder) Insert() error {
	return DB.Create(order).Error
}

// Update 更新订单
func (order *ProductOrder) Update() error {
	return DB.Save(order).Error
}

// GetProductOrderByTradeNo 根据交易号获取订单
func GetProductOrderByTradeNo(tradeNo string) (*ProductOrder, error) {
	if tradeNo == "" {
		return nil, errors.New("交易号为空")
	}
	order := &ProductOrder{}
	err := DB.Where("trade_no = ?", tradeNo).First(order).Error
	return order, err
}

// GetProductOrderById 根据ID获取订单
func GetProductOrderById(id int) (*ProductOrder, error) {
	if id == 0 {
		return nil, errors.New("id 为空")
	}
	order := &ProductOrder{}
	err := DB.First(order, "id = ?", id).Error
	return order, err
}

// CompleteProductOrder 完成商品订单并生成兑换码
func CompleteProductOrder(tradeNo string) (redemptionCode string, err error) {
	if tradeNo == "" {
		return "", errors.New("未提供交易号")
	}

	refCol := "`trade_no`"
	if common.UsingPostgreSQL {
		refCol = `"trade_no"`
	}

	var generatedCode string

	err = DB.Transaction(func(tx *gorm.DB) error {
		order := &ProductOrder{}

		// 行级锁，防止并发
		err := tx.Set("gorm:query_option", "FOR UPDATE").Where(refCol+" = ?", tradeNo).First(order).Error
		if err != nil {
			return errors.New("订单不存在")
		}

		// 检查订单状态
		if order.Status == common.TopUpStatusSuccess {
			// 已经完成，直接返回已生成的兑换码
			generatedCode = order.RedemptionCode
			return nil
		}

		if order.Status != common.TopUpStatusPending {
			return errors.New("订单状态错误")
		}

		// 生成兑换码
		key := common.GetUUID()
		var expiredTime int64 = 0
		if order.ExpireDays > 0 {
			expiredTime = common.GetTimestamp() + int64(order.ExpireDays*86400)
		}

		redemption := Redemption{
			UserId:       1, // 系统用户
			Name:         order.ProductName,
			Key:          key,
			CreatedTime:  common.GetTimestamp(),
			Quota:        order.ProductQuota,
			ExpiredTime:  expiredTime,
		}

		// 创建兑换码
		if err := tx.Create(&redemption).Error; err != nil {
			return err
		}

		// 更新商品库存
		if order.ProductId > 0 {
			product, err := GetProductById(order.ProductId)
			if err == nil && product.Stock > 0 {
				if err := tx.Model(&Product{}).Where("id = ?", order.ProductId).Updates(map[string]interface{}{
					"stock":      gorm.Expr("stock - ?", 1),
					"sold_count": gorm.Expr("sold_count + ?", 1),
				}).Error; err != nil {
					return err
				}
			}
		}

		// 更新订单状态
		order.Status = common.TopUpStatusSuccess
		order.CompleteTime = common.GetTimestamp()
		order.RedemptionCode = key
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		generatedCode = key
		return nil
	})

	if err != nil {
		return "", errors.New("订单处理失败: " + err.Error())
	}

	// 获取订单信息用于日志
	order, _ := GetProductOrderByTradeNo(tradeNo)
	if order != nil {
		// 记录日志
		RecordLog(1, LogTypeSystem, fmt.Sprintf("商品订单完成，订单号: %s，生成兑换码，额度: %v", tradeNo, logger.FormatQuota(order.ProductQuota)))
	}

	return generatedCode, nil
}

// GetAllProductOrders 获取所有商品订单（管理员）
func GetAllProductOrders(startIdx int, num int) (orders []*ProductOrder, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err = tx.Model(&ProductOrder{}).Count(&total).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Order("id desc").Limit(num).Offset(startIdx).Find(&orders).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// SearchProductOrders 搜索商品订单
func SearchProductOrders(keyword string, startIdx int, num int) (orders []*ProductOrder, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&ProductOrder{})
	if keyword != "" {
		like := "%%" + keyword + "%%"
		query = query.Where("trade_no LIKE ? OR email LIKE ? OR redemption_code LIKE ?", like, like, like)
	}

	if err = query.Count(&total).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = query.Order("id desc").Limit(num).Offset(startIdx).Find(&orders).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}
