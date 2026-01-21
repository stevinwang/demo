# 测试最佳实践

## 测试类型

### 1. 单元测试 (Unit Test)
- **范围**: 测试单个函数或方法
- **速度**: 快速执行
- **隔离**: 不依赖外部资源
- **目标**: 验证函数逻辑正确性

### 2. 集成测试 (Integration Test)
- **范围**: 测试多个组件协作
- **速度**: 较慢
- **依赖**: 可能需要数据库、网络等
- **目标**: 验证组件间交互

### 3. 端到端测试 (E2E Test)
- **范围**: 测试完整流程
- **速度**: 最慢
- **依赖**: 完整环境
- **目标**: 验证系统行为

## Go 测试

### 1. 测试文件命名
- 测试文件: `*_test.go`
- 测试函数: `Test*`
- 基准测试: `Benchmark*`
- 示例函数: `Example*`

### 2. 测试函数示例
```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a        int
        b        int
        expected int
    }{
        {"positive numbers", 1, 2, 3},
        {"negative numbers", -1, -2, -3},
        {"zero", 0, 0, 0},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; expected %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### 3. 表驱动测试
- 使用结构体定义测试用例
- 循环执行测试用例
- 清晰的测试输出

### 4. 测试辅助函数
```go
func assertEqual(t *testing.T, got, want int) {
    t.Helper()
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}
```

## 测试原则

### 1. 独立性
- 测试之间不应该相互依赖
- 可以并行执行
- 执行顺序不影响结果

### 2. 可重复性
- 相同输入应该产生相同结果
- 不依赖时间、随机数等
- 使用 mock 隔离外部依赖

### 3. 可读性
- 测试名称应该清晰描述测试内容
- 使用辅助函数提高可读性
- 添加必要的注释

### 4. 覆盖率
- 追求合理的覆盖率（通常 70-80%）
- 关注关键路径的覆盖率
- 使用工具检查覆盖率

## Mock 和 Stub

### 1. 接口 Mock
- 定义接口
- 创建 mock 实现
- 在测试中替换真实实现

### 2. 测试工具
- `testify`: 断言和 mock 工具
- `gomock`: 接口 mock 生成工具

## 思考记录

> 在这里记录你的测试经验和思考...
