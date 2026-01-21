# API 版本管理

API 版本管理是 API 设计的重要组成部分，良好的版本管理策略能够保证 API 的稳定性和可扩展性。

## 为什么需要版本管理？

1. **向后兼容性** - 新版本可能破坏现有客户端
2. **渐进式升级** - 允许客户端逐步迁移
3. **功能演进** - 支持新功能而不影响旧功能
4. **错误修复** - 修复问题而不破坏现有集成

## 版本管理策略

### 1. URL 版本控制（推荐）

在 URL 中包含版本号：

```
GET /v1/users
GET /v2/users
POST /v1/users
POST /v2/users
```

**优点**：
- 简单直观
- 易于理解和调试
- 支持同时运行多个版本

**缺点**：
- URL 不够简洁
- 需要维护多个版本

### 2. Header 版本控制

使用 HTTP Header 指定版本：

```
GET /users
Accept: application/vnd.api+json;version=1

GET /users
Accept: application/vnd.api+json;version=2
```

**优点**：
- URL 保持简洁
- 更符合 REST 原则

**缺点**：
- 不够直观
- 需要客户端支持

### 3. 查询参数版本控制

使用查询参数指定版本：

```
GET /users?version=1
GET /users?version=2
```

**优点**：
- 简单易用
- 向后兼容

**缺点**：
- 不够标准
- 可能与其他查询参数混淆

## 版本号规范

### 语义化版本（Semantic Versioning）

格式：`MAJOR.MINOR.PATCH`

- **MAJOR**：不兼容的 API 变更
- **MINOR**：向后兼容的功能新增
- **PATCH**：向后兼容的问题修复

**示例**：
- `v1.0.0` - 初始版本
- `v1.1.0` - 新增功能（向后兼容）
- `v1.1.1` - 修复问题（向后兼容）
- `v2.0.0` - 重大变更（不兼容）

### 简化版本（推荐用于 API）

只使用主版本号：

```
/v1/users
/v2/users
```

**规则**：
- 主版本号变更：不兼容的变更
- 同一主版本内：保持向后兼容

## 版本变更类型

### 1. 不兼容变更（需要新版本）

#### 删除字段
```json
// v1
{
  "id": 123,
  "name": "John",
  "email": "john@example.com"
}

// v2 - 删除 email 字段
{
  "id": 123,
  "name": "John"
}
```

#### 修改字段类型
```json
// v1
{
  "id": "123"  // 字符串
}

// v2
{
  "id": 123    // 数字
}
```

#### 修改字段名称
```json
// v1
{
  "userName": "John"
}

// v2
{
  "username": "John"  // 小写
}
```

#### 修改必需字段
```json
// v1
{
  "name": "John"  // 可选
}

// v2
{
  "name": "John",  // 必需
  "email": "john@example.com"  // 新增必需字段
}
```

### 2. 兼容变更（可以在同一版本）

#### 添加新字段
```json
// v1
{
  "id": 123,
  "name": "John"
}

// v1（兼容）
{
  "id": 123,
  "name": "John",
  "email": "john@example.com"  // 新增可选字段
}
```

#### 添加新端点
```
// v1
GET /v1/users
POST /v1/users

// v1（兼容）
GET /v1/users
POST /v1/users
GET /v1/users/search  // 新增端点
```

#### 添加新的查询参数
```
// v1
GET /v1/users

// v1（兼容）
GET /v1/users?status=active  // 新增查询参数
```

## 版本管理最佳实践

### 1. 明确版本策略

**策略选择**：
- 使用 URL 版本控制（/v1/, /v2/）
- 主版本号变更表示不兼容变更
- 同一主版本内保持向后兼容

### 2. 保持向后兼容

**原则**：
- 不删除现有字段（标记为 deprecated）
- 不修改字段类型
- 不修改必需字段为可选
- 新增字段设为可选

**示例**：
```json
// v1
{
  "id": 123,
  "name": "John",
  "email": "john@example.com"  // 标记为 deprecated
}

// v2
{
  "id": 123,
  "name": "John",
  "email": "john@example.com",  // 保留但标记 deprecated
  "contact": {
    "email": "john@example.com"  // 新的推荐字段
  }
}
```

### 3. 使用 Deprecation 标记

在响应中标记即将废弃的字段：

```json
{
  "data": {
    "id": 123,
    "name": "John",
    "email": "john@example.com"  // deprecated
  },
  "deprecated": {
    "fields": ["email"],
    "message": "The 'email' field is deprecated. Use 'contact.email' instead.",
    "sunsetDate": "2024-12-31"
  }
}
```

或在响应头中：

```
Deprecation: true
Sunset: Sat, 31 Dec 2024 23:59:59 GMT
Link: <https://api.example.com/v2/users>; rel="successor-version"
```

### 4. 提供迁移指南

为每个新版本提供迁移指南：

```markdown
# 从 v1 迁移到 v2

## 主要变更
1. `email` 字段已废弃，使用 `contact.email`
2. `id` 字段类型从字符串改为数字
3. 新增 `metadata` 字段

## 迁移步骤
1. 更新 API 版本号
2. 更新字段映射
3. 测试所有功能
```

### 5. 版本生命周期管理

**阶段**：
1. **Current** - 当前推荐版本
2. **Supported** - 仍支持但不再推荐
3. **Deprecated** - 已废弃，即将停止支持
4. **Sunset** - 已停止支持

**时间线**：
```
v1 (Current)     → v2 (Current)
  ↓                    ↓
v1 (Supported)   → v2 (Supported)
  ↓                    ↓
v1 (Deprecated)  → v2 (Deprecated)
  ↓                    ↓
v1 (Sunset)      → v2 (Sunset)
```

### 6. 版本支持策略

**建议**：
- 同时支持最多 2-3 个主版本
- 每个版本至少支持 1-2 年
- 提前 6 个月通知版本废弃

## 版本变更检查清单

### 创建新版本前
- [ ] 是否真的需要新版本？
- [ ] 是否可以通过兼容方式实现？
- [ ] 是否提供了迁移指南？
- [ ] 是否设置了废弃时间表？

### 版本发布后
- [ ] 是否更新了文档？
- [ ] 是否通知了客户端？
- [ ] 是否提供了迁移工具？
- [ ] 是否监控了版本使用情况？

## 示例：版本演进

### v1.0.0 - 初始版本
```
GET /v1/users
Response:
{
  "id": "123",
  "name": "John",
  "email": "john@example.com"
}
```

### v1.1.0 - 兼容更新
```
GET /v1/users
Response:
{
  "id": "123",
  "name": "John",
  "email": "john@example.com",
  "createdAt": "2024-01-01T00:00:00Z"  // 新增字段
}
```

### v2.0.0 - 不兼容更新
```
GET /v2/users
Response:
{
  "id": 123,  // 类型变更：字符串 → 数字
  "name": "John",
  "contact": {
    "email": "john@example.com"  // 字段位置变更
  },
  "createdAt": "2024-01-01T00:00:00Z"
}
```

## 思考记录

> 在这里记录你的 API 版本管理经验和思考...
