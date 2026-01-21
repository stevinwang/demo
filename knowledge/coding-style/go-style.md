# Go 语言编程风格

## 代码组织

### 包结构
```
project/
├── cmd/           # 可执行文件入口
├── pkg/           # 可被外部导入的包
├── internal/      # 内部包，外部不可导入
├── api/           # API 定义
├── configs/       # 配置文件
└── docs/          # 文档
```

### 命名规范

#### 包名
- 简短、小写、单数形式
- 避免使用下划线或混合大小写
- 例如: `user`, `http`, `util`

#### 变量和函数
- 驼峰命名 (camelCase)
- 公开的函数和变量使用大写开头
- 私有使用小写开头
- 例如: `GetUser()`, `userName`

#### 常量
- 全大写，下划线分隔
- 例如: `MAX_RETRY_COUNT`, `DEFAULT_TIMEOUT`

#### 接口
- 通常以 `-er` 结尾
- 例如: `Reader`, `Writer`, `Handler`

## 代码风格

### 错误处理
```go
// 好的做法
if err != nil {
    return fmt.Errorf("failed to process: %w", err)
}

// 避免忽略错误
result, _ := someFunction() // 不推荐
```

### 注释
- 公开的函数、类型、变量必须有注释
- 注释应该以被注释的内容开头
- 使用完整的句子

```go
// GetUser retrieves a user by ID.
// Returns an error if the user is not found.
func GetUser(id int) (*User, error) {
    // ...
}
```

### 函数设计
- 函数应该简短，职责单一
- 参数不宜过多（超过3个考虑使用结构体）
- 返回错误而不是 panic

## 最佳实践

### 1. 使用接口而非具体类型
```go
type Reader interface {
    Read([]byte) (int, error)
}
```

### 2. 避免全局变量
- 使用依赖注入
- 通过参数传递

### 3. 并发安全
- 使用 channel 进行通信
- 使用 sync 包保护共享资源
- 避免数据竞争

### 4. 资源管理
- 使用 defer 确保资源释放
- 及时关闭文件、连接等

## 思考记录

> 在这里记录你的 Go 编程风格思考和经验...
