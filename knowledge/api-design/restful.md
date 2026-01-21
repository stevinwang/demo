# RESTful API 设计原则

## 什么是 REST？

**REST (Representational State Transfer)** 是一种架构风格，用于设计网络应用程序的 API。

## REST 核心概念

### 1. 资源 (Resource)
- 资源是 API 中的核心概念
- 使用名词表示资源，而不是动词
- 资源通过 URI 标识

**示例**：
```
✅ 好的设计
GET /users
GET /users/123
GET /users/123/orders

❌ 不好的设计
GET /getUsers
GET /getUserById?id=123
POST /createUser
```

### 2. HTTP 方法
使用标准 HTTP 方法表示操作：

| HTTP 方法 | 用途 | 幂等性 | 安全性 |
|----------|------|--------|--------|
| GET | 获取资源 | 是 | 是 |
| POST | 创建资源 | 否 | 否 |
| PUT | 更新资源（完整替换） | 是 | 否 |
| PATCH | 更新资源（部分更新） | 否 | 否 |
| DELETE | 删除资源 | 是 | 否 |

### 3. 状态码
使用标准 HTTP 状态码表示结果：

#### 2xx 成功
- `200 OK` - 请求成功
- `201 Created` - 资源创建成功
- `204 No Content` - 请求成功，无返回内容

#### 4xx 客户端错误
- `400 Bad Request` - 请求参数错误
- `401 Unauthorized` - 未认证
- `403 Forbidden` - 无权限
- `404 Not Found` - 资源不存在
- `409 Conflict` - 资源冲突
- `422 Unprocessable Entity` - 请求格式正确但语义错误

#### 5xx 服务器错误
- `500 Internal Server Error` - 服务器内部错误
- `503 Service Unavailable` - 服务不可用

## RESTful API 设计原则

### 1. 使用名词，避免动词

```
✅ 好的设计
GET /users
GET /users/123
POST /users
PUT /users/123
DELETE /users/123

❌ 不好的设计
GET /getUsers
POST /createUser
PUT /updateUser/123
DELETE /deleteUser/123
```

### 2. 使用复数形式

```
✅ 好的设计
GET /users
GET /orders
GET /products

❌ 不好的设计
GET /user
GET /order
GET /product
```

### 3. 使用层级结构表示资源关系

```
✅ 好的设计
GET /users/123/orders          # 获取用户的所有订单
GET /users/123/orders/456      # 获取用户的特定订单
GET /orders/456/items           # 获取订单的所有商品

❌ 不好的设计
GET /getUserOrders?userId=123
GET /getOrderItems?orderId=456
```

### 4. 使用查询参数进行过滤、排序、分页

```
✅ 好的设计
GET /users?status=active&role=admin    # 过滤
GET /users?sort=name&order=asc         # 排序
GET /users?page=1&limit=20             # 分页
GET /users?fields=id,name,email         # 字段选择

❌ 不好的设计
GET /getActiveAdminUsers
GET /getUsersSortedByName
GET /getUsersPage1
```

### 5. 使用 HTTP 状态码，不要自定义

```
✅ 好的设计
HTTP/1.1 200 OK
HTTP/1.1 201 Created
HTTP/1.1 404 Not Found
HTTP/1.1 400 Bad Request

❌ 不好的设计
HTTP/1.1 200 OK
{
  "code": 404,
  "message": "Not Found"
}
```

### 6. 返回标准化的响应格式

#### 成功响应
```json
{
  "data": {
    "id": 123,
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

#### 列表响应
```json
{
  "data": [
    {"id": 1, "name": "User 1"},
    {"id": 2, "name": "User 2"}
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "totalPages": 5
  }
}
```

#### 错误响应
```json
{
  "error": {
    "code": "USER_NOT_FOUND",
    "message": "User with ID 123 not found",
    "details": {
      "userId": 123
    }
  }
}
```

### 7. 使用版本控制

```
✅ 好的设计
GET /v1/users
GET /v2/users

或者使用 Header
Accept: application/vnd.api+json;version=1
```

### 8. 使用适当的 Content-Type

```
Content-Type: application/json
Accept: application/json
```

### 9. 支持字段选择（Field Selection）

```
GET /users?fields=id,name,email
```

### 10. 使用 HATEOAS（可选）

HATEOAS (Hypermedia as the Engine of Application State) 在响应中包含相关链接：

```json
{
  "data": {
    "id": 123,
    "name": "John Doe"
  },
  "links": {
    "self": "/users/123",
    "orders": "/users/123/orders"
  }
}
```

## 常见设计模式

### 1. 资源嵌套

```
GET /users/123/orders           # 获取用户的所有订单
POST /users/123/orders          # 为用户创建订单
GET /users/123/orders/456       # 获取用户的特定订单
```

### 2. 批量操作

```
POST /users/batch               # 批量创建用户
PUT /users/batch                # 批量更新用户
DELETE /users/batch             # 批量删除用户

Body:
{
  "ids": [1, 2, 3]
}
```

### 3. 搜索和过滤

```
GET /users?q=john               # 搜索
GET /users?status=active        # 过滤
GET /users?minAge=18&maxAge=65 # 范围过滤
```

### 4. 排序

```
GET /users?sort=name            # 按名称排序（默认升序）
GET /users?sort=-name          # 按名称降序
GET /users?sort=name,email      # 多字段排序
```

### 5. 分页

```
GET /users?page=1&limit=20

Response:
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "totalPages": 5,
    "hasNext": true,
    "hasPrev": false
  }
}
```

### 6. 字段选择

```
GET /users?fields=id,name,email
```

## 命名规范

### 1. 使用小写字母和连字符

```
✅ 好的设计
GET /user-profiles
GET /order-items

❌ 不好的设计
GET /userProfiles
GET /UserProfiles
GET /user_profiles
```

### 2. 避免文件扩展名

```
✅ 好的设计
GET /users/123

❌ 不好的设计
GET /users/123.json
GET /users/123.xml
```

### 3. 使用有意义的资源名称

```
✅ 好的设计
GET /users
GET /orders
GET /products

❌ 不好的设计
GET /u
GET /o
GET /p
```

## 请求和响应设计

### 1. 请求体设计

#### 创建资源
```json
POST /users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

#### 更新资源（PUT - 完整替换）
```json
PUT /users/123
Content-Type: application/json

{
  "name": "John Doe Updated",
  "email": "john.updated@example.com",
  "age": 31
}
```

#### 更新资源（PATCH - 部分更新）
```json
PATCH /users/123
Content-Type: application/json

{
  "age": 31
}
```

### 2. 响应体设计

#### 单一资源
```json
{
  "data": {
    "id": 123,
    "name": "John Doe",
    "email": "john@example.com",
    "createdAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 资源列表
```json
{
  "data": [
    {
      "id": 1,
      "name": "User 1"
    },
    {
      "id": 2,
      "name": "User 2"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 100
  }
}
```

#### 错误响应
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ]
  }
}
```

## 最佳实践

### 1. 保持一致性
- 使用统一的命名规范
- 使用统一的响应格式
- 使用统一的状态码

### 2. 提供清晰的文档
- 使用 OpenAPI/Swagger 规范
- 提供请求/响应示例
- 说明错误情况

### 3. 考虑性能
- 支持字段选择，减少数据传输
- 支持分页，避免返回大量数据
- 使用缓存头（Cache-Control）

### 4. 安全性
- 使用 HTTPS
- 实施认证和授权
- 验证和清理输入
- 防止 SQL 注入、XSS 等攻击

### 5. 版本控制
- 使用 URL 版本控制（/v1/, /v2/）
- 或使用 Header 版本控制
- 保持向后兼容

### 6. 错误处理
- 返回有意义的错误信息
- 使用标准 HTTP 状态码
- 提供错误详情和解决建议

## 常见错误

### 1. 在 URL 中使用动词
```
❌ GET /getUsers
✅ GET /users
```

### 2. 使用错误的 HTTP 方法
```
❌ GET /users/123/delete
✅ DELETE /users/123
```

### 3. 忽略 HTTP 状态码
```
❌ 所有请求都返回 200 OK
✅ 使用适当的状态码（201, 404, 400 等）
```

### 4. 返回不一致的响应格式
```
❌ 有时返回 {data: ...}，有时直接返回数据
✅ 始终使用统一的响应格式
```

### 5. 过度嵌套
```
❌ GET /users/123/orders/456/items/789/reviews/101
✅ GET /reviews/101?orderItemId=789
```

## 思考记录

> 在这里记录你的 RESTful API 设计经验和思考...
