# 命名规范

## 通用原则

### 1. 清晰性优于简洁性
- 使用有意义的名称
- 避免缩写（除非是广泛认知的）
- 名称应该表达意图

### 2. 一致性
- 在整个项目中保持命名风格一致
- 遵循语言和框架的约定

### 3. 避免误导
- 不要使用与类型不符的名称
- 避免使用容易混淆的名称

## 不同语言的命名规范

### Go
- **包名**: 小写，单数形式
- **公开标识符**: 大写开头，驼峰命名
- **私有标识符**: 小写开头，驼峰命名
- **常量**: 全大写，下划线分隔

### 示例
```go
// 包名
package user

// 公开函数
func GetUserByID(id int) (*User, error)

// 私有函数
func validateUser(u *User) error

// 常量
const MAX_RETRY_COUNT = 3
```

## 命名模式

### 布尔值
- 使用 `is`, `has`, `can`, `should` 等前缀
- 例如: `isValid`, `hasPermission`, `canEdit`

### 集合
- 使用复数形式
- 例如: `users`, `items`, `configs`

### 函数命名
- **获取**: `Get`, `Fetch`, `Retrieve`
- **设置**: `Set`, `Update`, `Modify`
- **创建**: `Create`, `New`, `Make`
- **删除**: `Delete`, `Remove`, `Clear`
- **检查**: `Is`, `Has`, `Contains`, `Exists`

## 思考记录

> 在这里记录你的命名规范思考和经验...
