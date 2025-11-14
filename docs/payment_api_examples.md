# 付费系统API调用示例

## 环境变量

```bash
# 服务器地址
API_URL="http://localhost:3000"

# 管理员Token（登录后获取）
ADMIN_TOKEN="sk-admin-xxxxx"

# 用户Token（登录后获取）
USER_TOKEN="sk-user-xxxxx"
```

## 1. 商品管理示例

### 1.1 创建商品套餐

```bash
# 创建基础套餐
curl -X POST ${API_URL}/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "name": "基础套餐",
    "description": "适合轻度使用，10万tokens",
    "price": 5.0,
    "quota": 100000,
    "stock": -1,
    "status": 1,
    "sort": 1,
    "badge": "推荐",
    "expire_days": 30
  }'

# 创建标准套餐
curl -X POST ${API_URL}/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "name": "标准套餐",
    "description": "适合中度使用，50万tokens",
    "price": 15.0,
    "quota": 500000,
    "stock": -1,
    "status": 1,
    "sort": 2,
    "badge": "热卖",
    "expire_days": 60
  }'

# 创建专业套餐
curl -X POST ${API_URL}/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "name": "专业套餐",
    "description": "适合重度使用，120万tokens",
    "price": 30.0,
    "quota": 1200000,
    "stock": 100,
    "status": 1,
    "sort": 3,
    "badge": "超值",
    "expire_days": 90
  }'
```

### 1.2 查询商品

```bash
# 获取所有商品（公开接口）
curl ${API_URL}/api/product

# 搜索商品
curl "${API_URL}/api/product/search?keyword=基础"

# 获取单个商品
curl ${API_URL}/api/product/1
```

### 1.3 更新商品

```bash
# 更新商品价格
curl -X PUT ${API_URL}/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "id": 1,
    "name": "基础套餐（限时优惠）",
    "description": "适合轻度使用，10万tokens",
    "price": 4.0,
    "quota": 100000,
    "stock": -1,
    "status": 1,
    "sort": 1,
    "badge": "限时",
    "expire_days": 30
  }'
```

### 1.4 删除商品

```bash
curl -X DELETE ${API_URL}/api/product/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

## 2. 客户购买流程

### 2.1 方式一：已注册用户购买（扣除余额）

```bash
# 1. 查看商品列表
curl ${API_URL}/api/product

# 2. 购买商品
curl -X POST ${API_URL}/api/product/purchase \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${USER_TOKEN}" \
  -d '{
    "product_id": 1
  }'

# 返回示例：
# {
#   "success": true,
#   "message": "购买成功",
#   "data": {
#     "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
#     "quota": 100000,
#     "expired_time": 1704067200
#   }
# }
```

### 2.2 方式二：在线支付购买（未注册用户）

```bash
# 1. 创建订单
ORDER_RESPONSE=$(curl -X POST ${API_URL}/api/product_order/create \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "email": "customer@example.com",
    "contact_info": "微信: wx123456"
  }')

echo $ORDER_RESPONSE

# 提取trade_no
TRADE_NO=$(echo $ORDER_RESPONSE | jq -r '.data.trade_no')

# 2. 请求支付（根据实际配置的支付渠道）
curl -X POST ${API_URL}/api/product_order/payment \
  -H "Content-Type: application/json" \
  -d "{
    \"trade_no\": \"${TRADE_NO}\",
    \"payment_method\": \"stripe\"
  }"

# 3. 支付完成后，查询兑换码
curl "${API_URL}/api/product_order/redemption_code?trade_no=${TRADE_NO}"

# 4. 查询订单状态
curl "${API_URL}/api/product_order/status?trade_no=${TRADE_NO}"
```

## 3. 兑换码管理

### 3.1 批量生成兑换码

```bash
# 生成100个兑换码
curl -X POST ${API_URL}/api/redemption/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "name": "新年活动",
    "quota": 50000,
    "count": 100,
    "expired_time": 1704067200
  }'

# 返回示例：
# {
#   "success": true,
#   "message": "",
#   "data": [
#     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
#     "b2c3d4e5-f6g7-8901-bcde-fg2345678901",
#     ...
#   ]
# }
```

### 3.2 导出兑换码

```bash
# 导出为CSV
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/redemption/export?format=csv" \
  -o redemptions.csv

# 导出为JSON
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/redemption/export?format=json" \
  > redemptions.json
```

### 3.3 查询兑换码

```bash
# 获取所有兑换码
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/redemption/"

# 搜索兑换码
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/redemption/search?keyword=新年"

# 获取单个兑换码
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/redemption/1"
```

### 3.4 更新兑换码

```bash
# 禁用兑换码
curl -X PUT ${API_URL}/api/redemption/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "id": 1,
    "status": 2
  }'
```

### 3.5 删除兑换码

```bash
# 删除单个兑换码
curl -X DELETE ${API_URL}/api/redemption/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# 批量删除无效兑换码（已使用、已过期）
curl -X DELETE ${API_URL}/api/redemption/invalid \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

## 4. 订单管理

### 4.1 查询订单

```bash
# 获取所有订单（管理员）
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/product_order/"

# 搜索订单
curl -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  "${API_URL}/api/product_order/search?keyword=customer@example.com"
```

### 4.2 手动完成订单

```bash
# 当支付回调失败或需要手动处理订单时
curl -X POST ${API_URL}/api/product_order/complete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "trade_no": "PO20240101abcdefgh"
  }'
```

## 5. 用户使用兑换码

### 5.1 用户兑换

```bash
# 用户使用兑换码兑换额度
curl -X POST ${API_URL}/api/user/redeem \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${USER_TOKEN}" \
  -d '{
    "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  }'

# 返回示例：
# {
#   "success": true,
#   "message": "兑换成功，获得100000额度",
#   "data": {
#     "quota": 100000
#   }
# }
```

### 5.2 查询用户额度

```bash
# 查询当前用户信息和额度
curl -H "Authorization: Bearer ${USER_TOKEN}" \
  "${API_URL}/api/user/self"
```

## 6. 完整购买流程示例

```bash
#!/bin/bash

# 配置
API_URL="http://localhost:3000"
ADMIN_TOKEN="sk-admin-xxxxx"

echo "=== 第1步：创建商品 ==="
PRODUCT_RESPONSE=$(curl -s -X POST ${API_URL}/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d '{
    "name": "测试套餐",
    "description": "测试使用",
    "price": 1.0,
    "quota": 10000,
    "stock": 10,
    "status": 1,
    "sort": 1,
    "expire_days": 7
  }')

PRODUCT_ID=$(echo $PRODUCT_RESPONSE | jq -r '.data.id')
echo "商品ID: $PRODUCT_ID"

echo ""
echo "=== 第2步：创建订单 ==="
ORDER_RESPONSE=$(curl -s -X POST ${API_URL}/api/product_order/create \
  -H "Content-Type: application/json" \
  -d "{
    \"product_id\": ${PRODUCT_ID},
    \"email\": \"test@example.com\"
  }")

TRADE_NO=$(echo $ORDER_RESPONSE | jq -r '.data.trade_no')
echo "订单号: $TRADE_NO"

echo ""
echo "=== 第3步：模拟支付成功（管理员手动完成）==="
COMPLETE_RESPONSE=$(curl -s -X POST ${API_URL}/api/product_order/complete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -d "{
    \"trade_no\": \"${TRADE_NO}\"
  }")

REDEMPTION_CODE=$(echo $COMPLETE_RESPONSE | jq -r '.data.redemption_code')
echo "兑换码: $REDEMPTION_CODE"

echo ""
echo "=== 第4步：查询兑换码 ==="
curl -s "${API_URL}/api/product_order/redemption_code?trade_no=${TRADE_NO}" | jq

echo ""
echo "=== 完成！客户可以使用兑换码: $REDEMPTION_CODE ==="
```

## 7. Python示例

```python
import requests
import json

class PaymentSystemClient:
    def __init__(self, api_url, admin_token=None):
        self.api_url = api_url
        self.admin_token = admin_token
        self.headers = {
            "Content-Type": "application/json"
        }
        if admin_token:
            self.headers["Authorization"] = f"Bearer {admin_token}"

    def create_product(self, name, price, quota, **kwargs):
        """创建商品"""
        data = {
            "name": name,
            "price": price,
            "quota": quota,
            "stock": kwargs.get("stock", -1),
            "status": kwargs.get("status", 1),
            "description": kwargs.get("description", ""),
            "sort": kwargs.get("sort", 0),
            "badge": kwargs.get("badge", ""),
            "expire_days": kwargs.get("expire_days", 0)
        }
        response = requests.post(
            f"{self.api_url}/api/product",
            headers=self.headers,
            json=data
        )
        return response.json()

    def create_order(self, product_id, email, contact_info=""):
        """创建订单"""
        data = {
            "product_id": product_id,
            "email": email,
            "contact_info": contact_info
        }
        response = requests.post(
            f"{self.api_url}/api/product_order/create",
            json=data
        )
        return response.json()

    def complete_order(self, trade_no):
        """完成订单（管理员）"""
        data = {"trade_no": trade_no}
        response = requests.post(
            f"{self.api_url}/api/product_order/complete",
            headers=self.headers,
            json=data
        )
        return response.json()

    def get_redemption_code(self, trade_no):
        """获取兑换码"""
        response = requests.get(
            f"{self.api_url}/api/product_order/redemption_code",
            params={"trade_no": trade_no}
        )
        return response.json()

    def export_redemptions(self, format="csv"):
        """导出兑换码"""
        response = requests.get(
            f"{self.api_url}/api/redemption/export",
            headers=self.headers,
            params={"format": format}
        )
        if format == "csv":
            return response.text
        else:
            return response.json()

# 使用示例
if __name__ == "__main__":
    client = PaymentSystemClient(
        api_url="http://localhost:3000",
        admin_token="sk-admin-xxxxx"
    )

    # 创建商品
    product = client.create_product(
        name="Python测试套餐",
        price=5.0,
        quota=100000,
        description="通过Python API创建",
        expire_days=30
    )
    print("商品创建成功:", product)

    # 创建订单
    order = client.create_order(
        product_id=product["data"]["id"],
        email="python@example.com"
    )
    print("订单创建成功:", order)

    # 完成订单
    result = client.complete_order(order["data"]["trade_no"])
    print("订单完成:", result)

    # 获取兑换码
    code = client.get_redemption_code(order["data"]["trade_no"])
    print("兑换码:", code)
```

## 8. 错误处理

```bash
# 所有API返回格式统一
# 成功：
{
  "success": true,
  "message": "",
  "data": {...}
}

# 失败：
{
  "success": false,
  "message": "错误信息"
}

# 常见错误码：
# 400 - 请求参数错误
# 401 - 未授权（Token无效或过期）
# 403 - 权限不足
# 404 - 资源不存在
# 500 - 服务器内部错误
```

## 9. Webhook回调（TODO）

```bash
# 支付成功后，支付渠道会回调以下接口：
# Stripe: POST /api/stripe/webhook
# Creem: POST /api/creem/webhook
# Epay: GET /api/user/epay/notify

# 回调会自动完成订单并生成兑换码
```

## 10. 测试工具

```bash
# 使用httpie测试（更友好的HTTP客户端）
pip install httpie

# 创建商品
http POST ${API_URL}/api/product \
  Authorization:"Bearer ${ADMIN_TOKEN}" \
  name="测试" price:=5.0 quota:=100000 stock:=-1 status:=1

# 查询商品
http GET ${API_URL}/api/product

# 创建订单
http POST ${API_URL}/api/product_order/create \
  product_id:=1 email="test@example.com"
```
