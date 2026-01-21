# API 错误处理设计

良好的错误处理设计能够提高 API 的可用性和开发体验。

## 错误处理原则

### 1. 使用标准 HTTP 状态码
- 遵循 HTTP 标准
- 使用适当的状态码
- 不要自定义状态码

### 2. 提供有意义的错误信息
- 错误信息应该清晰明确
- 提供错误详情和解决建议
- 避免暴露敏感信息

### 3. 保持一致的错误格式
- 所有错误使用统一格式
- 便于客户端处理
- 便于调试和排查

## HTTP 状态码使用

### 2xx 成功
- `200 OK` - 请求成功
- `201 Created` - 资源创建成功
- `204 No Content` - 请求成功，无返回内容

### 4xx 客户端错误
- `400 Bad Request` - 请求参数错误
- `401 Unauthorized` - 未认证
- `403 Forbidden` - 无权限
- `404 Not Found` - 资源不存在
- `409 Conflict` - 资源冲突
- `422 Unprocessable Entity` - 请求格式正确但语义错误
- `429 Too Many Requests` - 请求过于频繁

### 5xx 服务器错误
- `500 Internal Server Error` - 服务器内部错误
- `503 Service Unavailable` - 服务不可用
- `504 Gateway Timeout` - 网关超时

## 错误响应格式

### 标准错误格式

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": {
      // 错误详情
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2024-01-01T00:00:00Z"
  }
}
```

### 字段说明

- **code**: 错误代码，机器可读
- **message**: 错误消息，人类可读
- **details**: 错误详情（可选）
- **requestId**: 请求 ID，用于追踪
- **timestamp**: 错误发生时间

## 常见错误场景

### 1. 验证错误（400 Bad Request）

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format",
        "value": "invalid-email"
      },
      {
        "field": "age",
        "message": "Age must be between 18 and 100",
        "value": 15
      }
    ],
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 2. 认证错误（401 Unauthorized）

```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authentication required",
    "details": {
      "reason": "Invalid or expired token"
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 3. 权限错误（403 Forbidden）

```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "Insufficient permissions",
    "details": {
      "required": "admin",
      "current": "user"
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 4. 资源不存在（404 Not Found）

```json
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "User with ID 123 not found",
    "details": {
      "resource": "user",
      "id": "123"
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 5. 资源冲突（409 Conflict）

```json
{
  "error": {
    "code": "RESOURCE_CONFLICT",
    "message": "User with email already exists",
    "details": {
      "resource": "user",
      "field": "email",
      "value": "john@example.com"
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 6. 服务器错误（500 Internal Server Error）

```json
{
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "An internal error occurred",
    "details": {
      "reference": "ERR-2024-001"
    },
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

## 错误代码规范

### 错误代码格式

使用大写字母和下划线：

```
VALIDATION_ERROR
UNAUTHORIZED
FORBIDDEN
RESOURCE_NOT_FOUND
RESOURCE_CONFLICT
INTERNAL_SERVER_ERROR
```

### 错误代码分类

#### 客户端错误（4xx）
- `VALIDATION_ERROR` - 验证错误
- `UNAUTHORIZED` - 未认证
- `FORBIDDEN` - 无权限
- `RESOURCE_NOT_FOUND` - 资源不存在
- `RESOURCE_CONFLICT` - 资源冲突
- `RATE_LIMIT_EXCEEDED` - 请求过于频繁

#### 服务器错误（5xx）
- `INTERNAL_SERVER_ERROR` - 服务器内部错误
- `SERVICE_UNAVAILABLE` - 服务不可用
- `DATABASE_ERROR` - 数据库错误
- `EXTERNAL_SERVICE_ERROR` - 外部服务错误

## 最佳实践

### 1. 提供详细的验证错误

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format",
        "code": "INVALID_FORMAT"
      },
      {
        "field": "age",
        "message": "Age must be between 18 and 100",
        "code": "OUT_OF_RANGE",
        "min": 18,
        "max": 100
      }
    ]
  }
}
```

### 2. 使用请求 ID 追踪

每个错误响应包含请求 ID，便于追踪和调试：

```json
{
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "An internal error occurred",
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 3. 不要暴露敏感信息

**错误**：
```json
{
  "error": {
    "message": "Database connection failed: password incorrect"
  }
}
```

**正确**：
```json
{
  "error": {
    "code": "DATABASE_ERROR",
    "message": "Unable to connect to database",
    "requestId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### 4. 提供解决建议

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests",
    "details": {
      "limit": 100,
      "remaining": 0,
      "resetAt": "2024-01-01T01:00:00Z"
    },
    "suggestion": "Please wait 1 hour before making more requests"
  }
}
```

### 5. 使用 Retry-After Header

对于限流错误，使用 Retry-After Header：

```
HTTP/1.1 429 Too Many Requests
Retry-After: 3600
Content-Type: application/json

{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests"
  }
}
```

## 错误处理检查清单

### 设计阶段
- [ ] 定义了错误代码规范
- [ ] 定义了错误响应格式
- [ ] 确定了状态码使用规则
- [ ] 考虑了安全性和隐私

### 实现阶段
- [ ] 所有错误使用统一格式
- [ ] 错误信息清晰明确
- [ ] 包含请求 ID 用于追踪
- [ ] 不暴露敏感信息

### 文档阶段
- [ ] 文档中列出了所有错误代码
- [ ] 提供了错误处理示例
- [ ] 说明了错误处理最佳实践

## 思考记录

> 在这里记录你的 API 错误处理经验和思考...
