# 聚合AI付费营业系统 - 快速入门

## 🎉 系统已安装完成！

本系统在 New API 的基础上增加了完整的付费营业功能，支持：
- ✅ 商品套餐管理
- ✅ 在线支付购买
- ✅ 自动生成兑换码
- ✅ 兑换码批量导出

## 📁 新增文件

### 后端代码
```
controller/
  ├── product.go          # 商品管理控制器
  └── product_order.go    # 订单管理控制器

model/
  ├── product.go          # 商品数据模型
  └── product_order.go    # 订单数据模型

router/
  └── api-router.go       # 路由配置（已更新）
```

### 文档
```
docs/
  ├── payment_system_guide.md     # 完整使用指南
  └── payment_api_examples.md     # API调用示例
```

## 🚀 5分钟快速开始

### 1. 启动服务

```bash
# 如果未启动，先启动服务
docker-compose up -d

# 或者直接运行
go run main.go
```

服务将在 `http://localhost:3000` 启动

### 2. 创建第一个商品

使用管理员账号登录后，创建商品：

```bash
curl -X POST http://localhost:3000/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{
    "name": "入门套餐",
    "description": "10万tokens，适合新手",
    "price": 5.0,
    "quota": 100000,
    "stock": -1,
    "status": 1,
    "expire_days": 30
  }'
```

### 3. 创建测试订单

```bash
curl -X POST http://localhost:3000/api/product_order/create \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "email": "test@example.com"
  }'
```

### 4. 模拟支付完成（管理员）

```bash
curl -X POST http://localhost:3000/api/product_order/complete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{
    "trade_no": "返回的订单号"
  }'
```

### 5. 获取兑换码

```bash
curl "http://localhost:3000/api/product_order/redemption_code?trade_no=订单号"
```

## 📚 核心API接口

### 商品管理（管理员）
```
POST   /api/product              # 创建商品
GET    /api/product              # 获取商品列表
PUT    /api/product              # 更新商品
DELETE /api/product/:id          # 删除商品
```

### 客户购买（公开）
```
GET    /api/product                        # 查看商品
POST   /api/product_order/create           # 创建订单
GET    /api/product_order/redemption_code  # 获取兑换码
```

### 兑换码管理（管理员）
```
POST   /api/redemption/          # 批量生成
GET    /api/redemption/export    # 导出（CSV/JSON）
DELETE /api/redemption/invalid   # 清理无效码
```

## 💰 使用场景

### 场景1：个人营业
1. 创建3-5个不同价位的商品
2. 配置在线支付（Stripe/易支付/Creem）
3. 客户下单 → 支付 → 自动获得兑换码
4. 客户注册账号 → 使用兑换码 → 开始使用

### 场景2：企业批量销售
1. 创建企业套餐商品
2. 管理员批量生成100个兑换码
3. 导出为CSV文件
4. 分发给企业客户
5. 员工各自使用兑换码激活

### 场景3：营销活动
1. 创建限时优惠商品（设置库存和有效期）
2. 发布活动链接
3. 客户抢购
4. 自动发放兑换码

## 🔧 数据库表

系统会自动创建以下数据表：

- `products` - 商品表
- `product_orders` - 订单表
- `redemptions` - 兑换码表（已存在，已增强）

## 📖 详细文档

- [完整使用指南](docs/payment_system_guide.md) - 系统概述、功能说明、最佳实践
- [API调用示例](docs/payment_api_examples.md) - Bash、Python示例、错误处理

## 🎯 推荐配置

### 基础套餐示例
```json
[
  {
    "name": "入门套餐",
    "price": 5.0,
    "quota": 100000,
    "badge": "推荐"
  },
  {
    "name": "标准套餐",
    "price": 15.0,
    "quota": 500000,
    "badge": "热卖"
  },
  {
    "name": "专业套餐",
    "price": 30.0,
    "quota": 1200000,
    "badge": "超值"
  }
]
```

## ⚠️ 注意事项

1. **安全性**
   - 商品管理需要管理员权限
   - 导出兑换码需要管理员权限
   - 使用HTTPS保护API调用

2. **支付集成**
   - 目前支付渠道需要额外配置
   - 可先使用管理员手动完成订单功能测试
   - 支持的支付方式：Stripe、Creem、易支付

3. **数据备份**
   - 定期备份 `products` 和 `product_orders` 表
   - 导出重要的兑换码

## 🔍 故障排查

### 问题：创建订单失败
```bash
# 检查商品是否存在且启用
curl http://localhost:3000/api/product

# 检查日志
docker-compose logs -f
```

### 问题：兑换码无法使用
```bash
# 检查兑换码状态
curl -H "Authorization: Bearer ADMIN_TOKEN" \
  "http://localhost:3000/api/redemption/search?keyword=兑换码"
```

### 问题：支付回调失败
```bash
# 使用管理员手动完成订单
curl -X POST http://localhost:3000/api/product_order/complete \
  -H "Authorization: Bearer ADMIN_TOKEN" \
  -d '{"trade_no": "订单号"}'
```

## 📞 获取帮助

- 查看 [完整使用指南](docs/payment_system_guide.md)
- 查看 [API示例文档](docs/payment_api_examples.md)
- 参考 [New API官方文档](https://docs.newapi.pro/)

## 🎁 功能特色

✨ **自动化**
- 支付成功自动生成兑换码
- 自动减少商品库存
- 自动记录销售日志

✨ **灵活性**
- 支持无限库存商品
- 支持兑换码有效期设置
- 支持商品排序和标签

✨ **管理便捷**
- 一键导出兑换码（CSV/JSON）
- 批量生成兑换码
- 手动完成订单功能

✨ **安全可靠**
- 事务保证数据一致性
- UUID确保兑换码唯一性
- 行级锁防止并发问题

## 🚀 开始营业吧！

现在你已经拥有了一个完整的聚合AI付费系统：

1. ✅ 创建你的商品套餐
2. ✅ 配置支付渠道（可选）
3. ✅ 开始接单赚钱！

祝生意兴隆！🎉
