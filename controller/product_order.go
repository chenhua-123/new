package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

// CreateProductOrder 创建商品订单
func CreateProductOrder(c *gin.Context) {
	var req struct {
		ProductId   int    `json:"product_id" binding:"required"`
		Email       string `json:"email"`
		ContactInfo string `json:"contact_info"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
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

	// 生成交易号
	tradeNo := "PO" + common.GetRandomString(20)

	// 创建订单
	order := model.ProductOrder{
		ProductId:     product.Id,
		ProductName:   product.Name,
		ProductQuota:  product.Quota,
		Price:         product.Price,
		TradeNo:       tradeNo,
		PaymentMethod: "pending",
		Status:        common.TopUpStatusPending,
		CreateTime:    common.GetTimestamp(),
		Email:         req.Email,
		ContactInfo:   req.ContactInfo,
		ExpireDays:    product.ExpireDays,
	}

	err = order.Insert()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "创建订单失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "订单创建成功",
		"data": gin.H{
			"order_id":  order.Id,
			"trade_no":  tradeNo,
			"price":     product.Price,
			"quota":     product.Quota,
		},
	})
}

// GetProductOrderStatus 获取商品订单状态
func GetProductOrderStatus(c *gin.Context) {
	tradeNo := c.Query("trade_no")
	if tradeNo == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "交易号不能为空",
		})
		return
	}

	order, err := model.GetProductOrderByTradeNo(tradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    order,
	})
}

// GetAllProductOrders 获取所有商品订单（管理员）
func GetAllProductOrders(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	orders, total, err := model.GetAllProductOrders(pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(orders)
	common.ApiSuccess(c, pageInfo)
}

// SearchProductOrders 搜索商品订单（管理员）
func SearchProductOrders(c *gin.Context) {
	keyword := c.Query("keyword")
	pageInfo := common.GetPageQuery(c)
	orders, total, err := model.SearchProductOrders(keyword, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(orders)
	common.ApiSuccess(c, pageInfo)
}

// ProcessProductOrderPayment 处理商品订单支付（Webhook回调）
func ProcessProductOrderPayment(c *gin.Context) {
	var req struct {
		TradeNo       string `json:"trade_no" binding:"required"`
		PaymentMethod string `json:"payment_method"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}

	// 完成订单并生成兑换码
	redemptionCode, err := model.CompleteProductOrder(req.TradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "支付成功",
		"data": gin.H{
			"redemption_code": redemptionCode,
		},
	})
}

// ManualCompleteProductOrder 手动完成商品订单（管理员）
func ManualCompleteProductOrder(c *gin.Context) {
	var req struct {
		TradeNo string `json:"trade_no" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}

	redemptionCode, err := model.CompleteProductOrder(req.TradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "订单完成成功",
		"data": gin.H{
			"redemption_code": redemptionCode,
		},
	})
}

// RequestProductPayment 请求商品支付（创建支付链接）
func RequestProductPayment(c *gin.Context) {
	var req struct {
		TradeNo       string `json:"trade_no" binding:"required"`
		PaymentMethod string `json:"payment_method" binding:"required"` // stripe, creem, epay
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}

	// 获取订单信息
	order, err := model.GetProductOrderByTradeNo(req.TradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单不存在",
		})
		return
	}

	if order.Status != common.TopUpStatusPending {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单状态错误",
		})
		return
	}

	// 更新支付方式
	order.PaymentMethod = req.PaymentMethod
	order.Update()

	// 根据支付方式创建支付链接
	switch req.PaymentMethod {
	case "stripe":
		// TODO: 集成Stripe支付
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "Stripe支付暂未实现，请联系管理员",
		})
	case "creem":
		// TODO: 集成Creem支付
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "Creem支付暂未实现，请联系管理员",
		})
	case "epay":
		// TODO: 集成易支付
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "易支付暂未实现，请联系管理员",
		})
	default:
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "不支持的支付方式",
		})
	}
}

// GetProductOrderRedemptionCode 获取订单的兑换码（用于支付成功后查询）
func GetProductOrderRedemptionCode(c *gin.Context) {
	tradeNo := c.Query("trade_no")
	if tradeNo == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "交易号不能为空",
		})
		return
	}

	order, err := model.GetProductOrderByTradeNo(tradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单不存在",
		})
		return
	}

	if order.Status != common.TopUpStatusSuccess {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单未完成",
			"data": gin.H{
				"status": order.Status,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取成功",
		"data": gin.H{
			"redemption_code": order.RedemptionCode,
			"quota":           order.ProductQuota,
			"product_name":    order.ProductName,
		},
	})
}
