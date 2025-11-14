# 聚合AI付费营业系统使用指南

## 📖 系统概述

这是一个基于 New API 的聚合AI付费营业系统，支持客户付费后自动获得兑换码来使用服务。系统提供了完整的商品管理、订单管理和兑换码管理功能。

## ✨ 核心功能

### 1. 商品管理
- 创建不同价格档位的商品套餐
- 设置商品名称、描述、价格、对应额度
- 支持库存管理（无限库存或有限库存）
- 支持兑换码有效期设置
- 商品排序和标签（推荐、热卖等）

### 2. 兑换码系统
- 自动生成唯一兑换码
- 支持批量导出（CSV/JSON格式）
- 兑换码状态管理（未使用/已使用/已禁用）
- 支持设置过期时间

### 3. 订单管理
- 创建商品订单
- 订单状态跟踪
- 支付成功后自动生成兑换码
- 管理员手动完成订单功能

## 🚀 快速开始

### 第一步：创建商品套餐

使用管理员账号登录后，通过API创建商品：

```bash
curl -X POST http://localhost:3000/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{
    "name": "基础套餐",
    "description": "适合个人使用，包含10万tokens",
    "price": 5.0,
    "quota": 100000,
    "stock": -1,
    "status": 1,
    "sort": 1,
    "badge": "推荐",
    "expire_days": 30
  }'
```

**参数说明：**
- `name`: 商品名称
- `description`: 商品描述
- `price`: 价格（美元）
- `quota`: 对应的额度
- `stock`: 库存（-1表示无限）
- `status`: 状态（1=启用，2=禁用）
- `sort`: 排序（数字越小越靠前）
- `badge`: 标签（如"推荐"、"热卖"等）
- `expire_days`: 兑换码有效期（天），0表示永久有效

### 第二步：客户购买流程

#### 方式1：已注册用户通过余额购买

```bash
# 1. 用户查看商品列表
curl http://localhost:3000/api/product

# 2. 用户购买商品（会扣除余额并直接生成兑换码）
curl -X POST http://localhost:3000/api/product/purchase \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer USER_TOKEN" \
  -d '{
    "product_id": 1
  }'

# 返回示例：
{
  "success": true,
  "message": "购买成功",
  "data": {
    "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "quota": 100000,
    "expired_time": 1704067200
  }
}
```

#### 方式2：未注册用户在线支付购买（推荐用于营业）

```bash
# 1. 创建订单
curl -X POST http://localhost:3000/api/product_order/create \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "email": "customer@example.com",
    "contact_info": "可选的联系方式"
  }'

# 返回示例：
{
  "success": true,
  "message": "订单创建成功",
  "data": {
    "order_id": 1,
    "trade_no": "PO20240101abcdefgh",
    "price": 5.0,
    "quota": 100000
  }
}

# 2. 请求支付（TODO: 需要配置支付渠道）
curl -X POST http://localhost:3000/api/product_order/payment \
  -H "Content-Type: application/json" \
  -d '{
    "trade_no": "PO20240101abcdefgh",
    "payment_method": "stripe"
  }'

# 3. 支付完成后查询兑换码
curl "http://localhost:3000/api/product_order/redemption_code?trade_no=PO20240101abcdefgh"

# 返回示例：
{
  "success": true,
  "message": "获取成功",
  "data": {
    "redemption_code": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "quota": 100000,
    "product_name": "基础套餐"
  }
}
```

### 第三步：使用兑换码

客户拿到兑换码后，可以在系统中兑换：

```bash
# 用户兑换码（需要先注册登录）
curl -X POST http://localhost:3000/api/user/topup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer USER_TOKEN" \
  -d '{
    "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  }'
```

兑换成功后，额度会自动充值到用户账户。

## 🔧 管理功能

### 商品管理API

```bash
# 获取所有商品
GET /api/product

# 搜索商品
GET /api/product/search?keyword=基础

# 获取单个商品
GET /api/product/1

# 更新商品
PUT /api/product
{
  "id": 1,
  "name": "基础套餐（优惠）",
  "price": 4.0,
  ...
}

# 删除商品
DELETE /api/product/1
```

### 订单管理API

```bash
# 获取所有订单（管理员）
GET /api/product_order/

# 搜索订单
GET /api/product_order/search?keyword=customer@example.com

# 手动完成订单（支付回调失败时使用）
POST /api/product_order/complete
{
  "trade_no": "PO20240101abcdefgh"
}
```

### 兑换码管理API

```bash
# 批量生成兑换码
POST /api/redemption/
{
  "name": "新年活动",
  "quota": 50000,
  "count": 100,
  "expired_time": 1704067200
}

# 导出兑换码为CSV
GET /api/redemption/export?format=csv

# 导出兑换码为JSON
GET /api/redemption/export?format=json

# 删除无效兑换码（已使用、已过期）
DELETE /api/redemption/invalid
```

## 📊 典型使用场景

### 场景1：个人营业

1. 创建3-5个不同价位的商品套餐
2. 客户通过在线支付购买（配置Stripe或其他支付渠道）
3. 支付成功后自动生成兑换码
4. 通过邮件或其他方式将兑换码发送给客户
5. 客户使用兑换码激活服务

### 场景2：企业批量销售

1. 创建企业套餐商品
2. 管理员批量生成兑换码
3. 导出兑换码为CSV
4. 分发给企业客户
5. 企业员工各自使用兑换码激活

### 场景3：营销活动

1. 创建限时优惠商品（设置库存和有效期）
2. 通过社交媒体推广
3. 客户在线购买
4. 自动获得兑换码
5. 统计销售数据

## 💡 最佳实践

### 1. 商品定价策略
```
基础套餐：$5  - 10万tokens  - 适合个人用户
标准套餐：$15 - 50万tokens  - 适合中度使用
专业套餐：$30 - 120万tokens - 适合重度使用
企业套餐：$100- 500万tokens - 适合团队使用
```

### 2. 库存管理
- 热门商品设置合理库存，避免超卖
- 定期检查库存，及时补充
- 使用 `stock: -1` 表示无限库存

### 3. 兑换码管理
- 定期清理已使用的兑换码
- 设置合理的有效期
- 导出兑换码时注意数据安全

### 4. 订单处理
- 配置自动支付回调
- 定期检查待处理订单
- 支付失败时可手动完成订单

## 🔐 安全建议

1. **API访问控制**
   - 商品查看：公开访问
   - 商品管理：仅管理员
   - 订单查询：需要提供交易号
   - 兑换码导出：仅管理员

2. **兑换码保护**
   - 使用UUID确保唯一性
   - 导出时使用HTTPS
   - 邮件发送时使用加密连接

3. **支付安全**
   - 使用正规支付渠道
   - 启用支付回调签名验证
   - 记录所有支付日志

## 📝 数据库表结构

### products 表
```sql
- id: 主键
- name: 商品名称
- description: 商品描述
- price: 价格
- quota: 额度
- stock: 库存
- status: 状态
- sort: 排序
- badge: 标签
- expire_days: 有效期
```

### product_orders 表
```sql
- id: 主键
- product_id: 商品ID
- trade_no: 交易号
- status: 订单状态
- redemption_code: 兑换码
- email: 购买者邮箱
- create_time: 创建时间
- complete_time: 完成时间
```

### redemptions 表
```sql
- id: 主键
- key: 兑换码
- name: 名称
- quota: 额度
- status: 状态
- created_time: 创建时间
- expired_time: 过期时间
- used_user_id: 使用者ID
```

## 🛠️ 故障排查

### 问题1：订单创建失败
- 检查商品ID是否存在
- 检查商品状态是否为启用
- 检查库存是否充足

### 问题2：兑换码无法使用
- 检查兑换码是否已过期
- 检查兑换码状态
- 确认用户已登录

### 问题3：支付回调失败
- 检查支付渠道配置
- 查看支付日志
- 可使用管理员手动完成订单

## 📞 技术支持

如有问题，请：
1. 查看系统日志
2. 检查API返回的错误信息
3. 参考New API官方文档：https://docs.newapi.pro/

## 🔄 后续开发计划

- [ ] 集成更多支付渠道（Stripe、支付宝、微信支付）
- [ ] 添加优惠券功能
- [ ] 添加会员等级系统
- [ ] 添加推荐返佣功能
- [ ] 开发前端购买页面
- [ ] 添加邮件自动发送功能
