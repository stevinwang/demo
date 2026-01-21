# API 安全设计

API 安全是 API 设计的基础，必须从一开始就考虑安全问题。

## 核心安全原则

### 1. 认证（Authentication）
- 确认用户身份
- 使用 Token、API Key 等方式

### 2. 授权（Authorization）
- 确认用户权限
- 基于角色的访问控制（RBAC）

### 3. 数据加密
- 传输加密（HTTPS）
- 敏感数据加密存储

### 4. 输入验证
- 验证所有输入
- 防止注入攻击

### 5. 限流和防护
- 防止滥用
- 防止 DDoS 攻击

## 认证方式

### 1. API Key

**使用场景**：服务间调用

```
GET /api/users
X-API-Key: your-api-key-here
```

**优点**：
- 简单易用
- 适合服务间调用

**缺点**：
- 安全性较低
- Key 泄露风险

### 2. Bearer Token（JWT）

**使用场景**：用户认证

```
GET /api/users
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**优点**：
- 无状态
- 可包含用户信息
- 适合分布式系统

**缺点**：
- Token 泄露风险
- 难以撤销

### 3. OAuth 2.0

**使用场景**：第三方授权

```
GET /api/users
Authorization: Bearer access-token-here
```

**流程**：
1. 用户授权
2. 获取授权码
3. 交换访问令牌
4. 使用令牌访问 API

### 4. Basic Authentication

**使用场景**：简单场景（不推荐用于生产）

```
GET /api/users
Authorization: Basic base64(username:password)
```

**注意**：必须使用 HTTPS

## 授权设计

### 1. 基于角色的访问控制（RBAC）

```
角色：
- admin: 所有权限
- user: 基本权限
- guest: 只读权限
```

### 2. 基于资源的访问控制

```
权限：
- users:read
- users:write
- users:delete
```

### 3. 权限检查示例

```go
// 检查用户是否有权限访问资源
func CheckPermission(userID int, resource string, action string) bool {
    // 实现权限检查逻辑
}
```

## 数据加密

### 1. 传输加密（HTTPS）

**必须使用 HTTPS**：
- 保护数据传输
- 防止中间人攻击
- 保护认证信息

### 2. 敏感数据加密存储

**需要加密的数据**：
- 密码（使用哈希，不要明文存储）
- 信用卡号
- 身份证号
- 其他敏感个人信息

### 3. 密码处理

**正确做法**：
```go
// 使用 bcrypt 哈希密码
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证密码
err := bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
```

**错误做法**：
```go
// ❌ 不要明文存储密码
// ❌ 不要使用 MD5、SHA1 等弱哈希
```

## 输入验证

### 1. 验证所有输入

**验证内容**：
- 数据类型
- 数据格式
- 数据范围
- 数据长度

**示例**：
```go
type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Age      int    `json:"age" validate:"required,min=18,max=100"`
}
```

### 2. 防止 SQL 注入

**使用参数化查询**：
```go
// ✅ 正确
db.Query("SELECT * FROM users WHERE id = ?", userID)

// ❌ 错误
db.Query(fmt.Sprintf("SELECT * FROM users WHERE id = %d", userID))
```

### 3. 防止 XSS 攻击

**转义输出**：
```go
// 转义 HTML 特殊字符
html.EscapeString(userInput)
```

### 4. 防止 CSRF 攻击

**使用 CSRF Token**：
```
POST /api/users
X-CSRF-Token: csrf-token-here
```

## 限流和防护

### 1. 限流策略

**限流算法**：
- **令牌桶**：允许突发流量
- **漏桶**：平滑流量
- **滑动窗口**：基于时间窗口

**限流级别**：
- 全局限流
- 用户限流
- IP 限流
- 端点限流

### 2. 限流响应

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests",
    "details": {
      "limit": 100,
      "remaining": 0,
      "resetAt": "2024-01-01T01:00:00Z"
    }
  }
}
```

**HTTP Header**：
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1704067200
Retry-After: 3600
```

### 3. DDoS 防护

**措施**：
- 使用 CDN
- 使用 WAF（Web Application Firewall）
- 监控异常流量
- 自动封禁恶意 IP

## 安全 Header

### 1. 安全响应头

```
Strict-Transport-Security: max-age=31536000; includeSubDomains
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
X-XSS-Protection: 1; mode=block
Content-Security-Policy: default-src 'self'
```

### 2. CORS 配置

```
Access-Control-Allow-Origin: https://example.com
Access-Control-Allow-Methods: GET, POST, PUT, DELETE
Access-Control-Allow-Headers: Content-Type, Authorization
Access-Control-Max-Age: 3600
```

## 日志和监控

### 1. 安全日志

**记录内容**：
- 认证失败
- 权限拒绝
- 异常请求
- 敏感操作

**注意**：
- 不要记录敏感信息（密码、Token）
- 记录请求 IP、时间、用户 ID

### 2. 监控告警

**监控指标**：
- 认证失败率
- 权限拒绝率
- 异常请求数
- API 调用频率

**告警规则**：
- 认证失败率 > 10%
- 异常请求数 > 100/分钟
- API 调用频率异常

## 安全检查清单

### 认证和授权
- [ ] 所有 API 端点都需要认证
- [ ] 使用强密码策略
- [ ] Token 有过期时间
- [ ] 支持 Token 撤销
- [ ] 实现权限检查

### 数据安全
- [ ] 使用 HTTPS
- [ ] 敏感数据加密存储
- [ ] 密码使用强哈希
- [ ] 不记录敏感信息

### 输入验证
- [ ] 验证所有输入
- [ ] 使用参数化查询
- [ ] 转义输出内容
- [ ] 防止注入攻击

### 限流和防护
- [ ] 实现限流机制
- [ ] 配置 DDoS 防护
- [ ] 监控异常流量
- [ ] 自动封禁恶意 IP

### 日志和监控
- [ ] 记录安全事件
- [ ] 监控安全指标
- [ ] 设置告警规则
- [ ] 定期审计日志

## 思考记录

> 在这里记录你的 API 安全设计经验和思考...
