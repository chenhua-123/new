package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetAllProducts 获取所有商品
func GetAllProducts(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	// 检查是否为管理员
	showAll := c.GetInt("role") >= common.RoleAdminUser
	products, total, err := model.GetAllProducts(pageInfo.GetStartIdx(), pageInfo.GetPageSize(), showAll)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(products)
	common.ApiSuccess(c, pageInfo)
}

// SearchProducts 搜索商品
func SearchProducts(c *gin.Context) {
	keyword := c.Query("keyword")
	pageInfo := common.GetPageQuery(c)
	showAll := c.GetInt("role") >= common.RoleAdminUser
	products, total, err := model.SearchProducts(keyword, pageInfo.GetStartIdx(), pageInfo.GetPageSize(), showAll)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(products)
	common.ApiSuccess(c, pageInfo)
}

// GetProduct 获取单个商品
func GetProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	product, err := model.GetProductById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    product,
	})
}

// AddProduct 添加商品
func AddProduct(c *gin.Context) {
	product := model.Product{}
	err := c.ShouldBindJSON(&product)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	if product.Name == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品名称不能为空",
		})
		return
	}

	if product.Price <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品价格必须大于0",
		})
		return
	}

	if product.Quota <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品额度必须大于0",
		})
		return
	}

	product.CreatedTime = common.GetTimestamp()
	product.UpdatedTime = common.GetTimestamp()

	err = product.Insert()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    product,
	})
}

// UpdateProduct 更新商品
func UpdateProduct(c *gin.Context) {
	product := model.Product{}
	err := c.ShouldBindJSON(&product)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	if product.Name == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品名称不能为空",
		})
		return
	}

	if product.Price <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品价格必须大于0",
		})
		return
	}

	if product.Quota <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品额度必须大于0",
		})
		return
	}

	product.UpdatedTime = common.GetTimestamp()

	err = product.Update()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    product,
	})
}

// DeleteProduct 删除商品
func DeleteProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}

	product, err := model.GetProductById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	err = product.Delete()
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

// PurchaseProduct 购买商品（生成兑换码）
func PurchaseProduct(c *gin.Context) {
	var req struct {
		ProductId int `json:"product_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}

	userId := c.GetInt("id")
	if userId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户未登录",
		})
		return
	}

	// 获取商品信息
	product, err := model.GetProductById(req.ProductId)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品不存在",
		})
		return
	}

	if product.Status != 1 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品已下架",
		})
		return
	}

	if product.Stock == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "商品库存不足",
		})
		return
	}

	// 检查用户余额
	user, err := model.GetUserById(userId, false)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "获取用户信息失败",
		})
		return
	}

	// 计算所需额度（价格 * QuotaPerUnit）
	requiredQuota := int(product.Price * common.QuotaPerUnit)

	if user.Quota < requiredQuota {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "余额不足，请先充值",
		})
		return
	}

	// 生成兑换码
	key := common.GetUUID()
	var expiredTime int64 = 0
	if product.ExpireDays > 0 {
		expiredTime = common.GetTimestamp() + int64(product.ExpireDays*86400)
	}

	redemption := model.Redemption{
		UserId:      userId,
		Name:        product.Name,
		Key:         key,
		CreatedTime: common.GetTimestamp(),
		Quota:       product.Quota,
		ExpiredTime: expiredTime,
	}

	// 开始事务：扣除用户额度、减少库存、生成兑换码
	err = model.DB.Transaction(func(tx *gorm.DB) error {
		// 扣除用户额度
		if err := tx.Model(&model.User{}).Where("id = ?", userId).Update("quota", gorm.Expr("quota - ?", requiredQuota)).Error; err != nil {
			return err
		}

		// 减少商品库存
		if product.Stock > 0 {
			if err := tx.Model(product).Updates(map[string]interface{}{
				"stock":      gorm.Expr("stock - ?", 1),
				"sold_count": gorm.Expr("sold_count + ?", 1),
			}).Error; err != nil {
				return err
			}
		}

		// 生成兑换码
		if err := tx.Create(&redemption).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "购买失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "购买成功",
		"data": gin.H{
			"key":          key,
			"quota":        product.Quota,
			"expired_time": expiredTime,
		},
	})
}
