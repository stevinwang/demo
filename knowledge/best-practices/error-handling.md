# 错误处理最佳实践

## 错误处理原则

### 1. 错误应该被明确处理
- 不要忽略错误
- 不要使用 `_` 忽略错误（除非有充分理由）
- 每个错误都应该有相应的处理逻辑

### 2. 错误信息应该有用
- 包含足够的上下文信息
- 使用 `fmt.Errorf` 包装错误，添加上下文
- 使用 `%w` 动词保留原始错误

### 3. 错误类型应该明确
- 定义自定义错误类型
- 使用错误码或错误常量
- 区分可恢复和不可恢复的错误

## Go 语言错误处理

### 基本模式
```go
result, err := someFunction()
if err != nil {
    return fmt.Errorf("failed to execute: %w", err)
}
```

### 自定义错误类型
```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}
```

### 错误检查
```go
var ErrNotFound = errors.New("not found")

func FindUser(id int) (*User, error) {
    // ...
    if user == nil {
        return nil, ErrNotFound
    }
    return user, nil
}

// 使用
user, err := FindUser(123)
if errors.Is(err, ErrNotFound) {
    // 处理未找到的情况
}
```

## 错误处理策略

### 1. 立即返回
- 遇到错误立即返回
- 避免嵌套的 if 语句

### 2. 错误包装
- 在错误传播过程中添加上下文
- 使用 `fmt.Errorf` 和 `%w`

### 3. 错误日志
- 在适当的层级记录错误
- 避免重复记录
- 包含足够的调试信息

## 思考记录

> 在这里记录你的错误处理经验和思考...
