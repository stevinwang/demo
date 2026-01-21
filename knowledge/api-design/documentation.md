# API 文档编写规范

良好的 API 文档能够提高开发效率，降低集成成本。

## 文档类型

### 1. 参考文档（Reference）
- API 端点列表
- 请求/响应格式
- 参数说明
- 错误码说明

### 2. 指南文档（Guide）
- 快速开始
- 认证指南
- 最佳实践
- 常见问题

### 3. 示例代码（Examples）
- 请求示例
- 响应示例
- 完整示例
- 代码片段

## 文档工具

### 1. OpenAPI/Swagger

**OpenAPI 规范**：
```yaml
openapi: 3.0.0
info:
  title: User API
  version: 1.0.0
paths:
  /users:
    get:
      summary: Get all users
      parameters:
        - name: page
          in: query
          schema:
            type: integer
      responses:
        '200':
          description: Success
          content:
            application/json:
              schema:
                type: object
```

**工具**：
- Swagger UI
- ReDoc
- Postman

### 2. API Blueprint

**格式**：
```
# Users API

## Get Users [GET /users]

+ Response 200 (application/json)
    + Body
        {
            "data": [...]
        }
```

## 文档内容

### 1. API 概览

**包含内容**：
- API 简介
- 版本信息
- 基础 URL
- 认证方式
- 通用规则

### 2. 端点文档

**每个端点应包含**：
- 端点 URL
- HTTP 方法
- 功能描述
- 请求参数
- 请求示例
- 响应格式
- 响应示例
- 错误情况
- 状态码

**示例**：
```markdown
## GET /users/{id}

获取指定用户信息

### 路径参数
- `id` (integer, required): 用户 ID

### 查询参数
- `fields` (string, optional): 返回字段，逗号分隔

### 请求示例
```bash
curl -X GET "https://api.example.com/v1/users/123?fields=id,name,email" \
  -H "Authorization: Bearer token"
```

### 响应示例
```json
{
  "data": {
    "id": 123,
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

### 错误情况
- `404 Not Found`: 用户不存在
- `401 Unauthorized`: 未认证
- `403 Forbidden`: 无权限
```

### 3. 数据模型

**定义数据模型**：
```markdown
## User 对象

| 字段 | 类型 | 说明 |
|------|------|------|
| id | integer | 用户 ID |
| name | string | 用户名称 |
| email | string | 邮箱地址 |
| createdAt | string | 创建时间（ISO 8601） |
```

### 4. 错误码说明

**错误码列表**：
```markdown
## 错误码

| 错误码 | HTTP 状态码 | 说明 |
|--------|------------|------|
| VALIDATION_ERROR | 400 | 验证错误 |
| UNAUTHORIZED | 401 | 未认证 |
| FORBIDDEN | 403 | 无权限 |
| RESOURCE_NOT_FOUND | 404 | 资源不存在 |
```

## 文档最佳实践

### 1. 清晰简洁
- 使用简洁的语言
- 避免技术术语（必要时解释）
- 提供清晰的示例

### 2. 完整准确
- 覆盖所有端点
- 说明所有参数
- 提供所有错误情况
- 保持文档更新

### 3. 易于理解
- 使用清晰的标题结构
- 提供代码示例
- 使用图表说明复杂概念

### 4. 可交互
- 提供在线文档
- 支持在线测试
- 提供代码生成工具

## 文档检查清单

### 内容完整性
- [ ] API 概览
- [ ] 所有端点文档
- [ ] 数据模型定义
- [ ] 错误码说明
- [ ] 认证指南
- [ ] 快速开始

### 示例代码
- [ ] 请求示例
- [ ] 响应示例
- [ ] 完整示例
- [ ] 多种语言示例

### 可读性
- [ ] 清晰的标题结构
- [ ] 合理的章节组织
- [ ] 代码高亮
- [ ] 图表说明

### 可维护性
- [ ] 版本控制
- [ ] 更新日志
- [ ] 反馈渠道
- [ ] 定期审查

## 思考记录

> 在这里记录你的 API 文档编写经验和思考...
