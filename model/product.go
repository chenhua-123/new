package model

import (
	"errors"

	"gorm.io/gorm"
)

// Product 商品套餐模型
type Product struct {
	Id          int            `json:"id"`
	Name        string         `json:"name" gorm:"type:varchar(50);index"`               // 商品名称
	Description string         `json:"description" gorm:"type:varchar(255)"`             // 商品描述
	Price       float64        `json:"price"`                                            // 价格（美元）
	Quota       int            `json:"quota"`                                            // 对应的额度
	Stock       int            `json:"stock" gorm:"default:-1"`                          // 库存，-1表示无限
	Status      int            `json:"status" gorm:"default:1"`                          // 状态：1启用，2禁用
	Sort        int            `json:"sort" gorm:"default:0"`                            // 排序，数字越小越靠前
	CreatedTime int64          `json:"created_time" gorm:"bigint"`                       // 创建时间
	UpdatedTime int64          `json:"updated_time" gorm:"bigint"`                       // 更新时间
	DeletedAt   gorm.DeletedAt `gorm:"index"`                                            // 软删除
	SoldCount   int            `json:"sold_count" gorm:"default:0"`                      // 已售数量
	Badge       string         `json:"badge" gorm:"type:varchar(20)"`                    // 标签：如"热卖"、"推荐"等
	ExpireDays  int            `json:"expire_days" gorm:"default:0"`                     // 兑换码有效期（天），0表示永久有效
}

// GetAllProducts 获取所有商品（分页）
func GetAllProducts(startIdx int, num int, showAll bool) (products []*Product, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&Product{})
	if !showAll {
		// 普通用户只显示启用的商品且库存充足的商品
		query = query.Where("status = ?", 1).Where("stock != 0")
	}

	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	err = query.Order("sort ASC, id DESC").Limit(num).Offset(startIdx).Find(&products).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetProductById 根据ID获取商品
func GetProductById(id int) (*Product, error) {
	if id == 0 {
		return nil, errors.New("id 为空")
	}
	product := &Product{}
	err := DB.First(product, "id = ?", id).Error
	return product, err
}

// Insert 插入商品
func (product *Product) Insert() error {
	return DB.Create(product).Error
}

// Update 更新商品
func (product *Product) Update() error {
	return DB.Model(product).Select(
		"name", "description", "price", "quota", "stock",
		"status", "sort", "updated_time", "badge", "expire_days",
	).Updates(product).Error
}

// Delete 删除商品（软删除）
func (product *Product) Delete() error {
	return DB.Delete(product).Error
}

// DecrementStock 减少库存
func (product *Product) DecrementStock() error {
	if product.Stock == -1 {
		// 无限库存，不需要减少
		return nil
	}
	if product.Stock <= 0 {
		return errors.New("库存不足")
	}
	return DB.Model(product).Updates(map[string]interface{}{
		"stock":      gorm.Expr("stock - ?", 1),
		"sold_count": gorm.Expr("sold_count + ?", 1),
	}).Error
}

// SearchProducts 搜索商品
func SearchProducts(keyword string, startIdx int, num int, showAll bool) (products []*Product, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&Product{})

	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if !showAll {
		query = query.Where("status = ?", 1).Where("stock != 0")
	}

	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	err = query.Order("sort ASC, id DESC").Limit(num).Offset(startIdx).Find(&products).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
