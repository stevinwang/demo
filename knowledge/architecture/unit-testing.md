# 单元测试设计

单元测试是保证代码质量的第一道防线，良好的单元测试设计能够提高代码的可维护性和可靠性。

## 单元测试的核心价值

### 1. 快速反馈
- 开发过程中立即发现问题
- 减少调试时间
- 提高开发效率

### 2. 文档作用
- 测试即文档，展示如何使用代码
- 说明代码的预期行为
- 帮助理解代码意图

### 3. 重构保障
- 重构时确保功能不变
- 提高重构信心
- 降低重构风险

### 4. 设计验证
- 验证设计是否合理
- 发现设计问题
- 推动更好的设计

## 单元测试设计原则

### 1. FIRST 原则

- **Fast (快速)**: 测试应该快速执行
- **Independent (独立)**: 测试之间应该相互独立
- **Repeatable (可重复)**: 测试结果应该可重复
- **Self-validating (自验证)**: 测试应该自动验证结果
- **Timely (及时)**: 测试应该及时编写

### 2. AAA 模式 (Arrange-Act-Assert)

```go
func TestCalculateTotal(t *testing.T) {
    // Arrange: 准备测试数据和环境
    items := []Item{
        {Price: 10.0, Quantity: 2},
        {Price: 20.0, Quantity: 1},
    }
    
    // Act: 执行被测试的操作
    total := CalculateTotal(items)
    
    // Assert: 验证结果
    expected := 40.0
    if total != expected {
        t.Errorf("CalculateTotal() = %v, want %v", total, expected)
    }
}
```

### 3. 测试命名规范

**格式**: `Test[FunctionName]_[Scenario]_[ExpectedResult]`

```go
// ✅ 好的命名
func TestCalculateTotal_WithValidItems_ReturnsCorrectTotal(t *testing.T)
func TestGetUser_WithInvalidID_ReturnsError(t *testing.T)
func TestProcessOrder_WithEmptyCart_ReturnsError(t *testing.T)

// ❌ 不好的命名
func TestCalculateTotal(t *testing.T)  // 不够具体
func Test1(t *testing.T)              // 无意义
func TestCalculate(t *testing.T)      // 不完整
```

## 测试用例设计方法

### 1. 等价类划分

将输入数据划分为等价类，每个等价类选择一个代表值进行测试。

**示例**: 年龄验证（18-100岁）

```go
func TestValidateAge(t *testing.T) {
    tests := []struct {
        name    string
        age     int
        wantErr bool
    }{
        // 有效等价类
        {"valid age: 18", 18, false},
        {"valid age: 50", 50, false},
        {"valid age: 100", 100, false},
        
        // 无效等价类：小于18
        {"invalid age: 17", 17, true},
        {"invalid age: 0", 0, true},
        {"invalid age: -1", -1, true},
        
        // 无效等价类：大于100
        {"invalid age: 101", 101, true},
        {"invalid age: 200", 200, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateAge(tt.age)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateAge(%d) error = %v, wantErr %v", 
                    tt.age, err, tt.wantErr)
            }
        })
    }
}
```

### 2. 边界值分析

测试边界值和边界值附近的值。

**示例**: 数组索引访问

```go
func TestGetItem(t *testing.T) {
    items := []string{"a", "b", "c"}
    
    tests := []struct {
        name    string
        index   int
        want    string
        wantErr bool
    }{
        {"first item", 0, "a", false},           // 下边界
        {"middle item", 1, "b", false},
        {"last item", 2, "c", false},           // 上边界
        {"before first", -1, "", true},          // 下边界-1
        {"after last", 3, "", true},            // 上边界+1
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := GetItem(items, tt.index)
            if (err != nil) != tt.wantErr {
                t.Errorf("GetItem() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("GetItem() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### 3. 错误场景测试

测试各种错误情况和异常路径。

```go
func TestProcessPayment(t *testing.T) {
    tests := []struct {
        name    string
        payment *Payment
        wantErr error
    }{
        {
            name: "insufficient balance",
            payment: &Payment{Amount: 1000, Balance: 500},
            wantErr: ErrInsufficientBalance,
        },
        {
            name: "invalid amount",
            payment: &Payment{Amount: -100, Balance: 1000},
            wantErr: ErrInvalidAmount,
        },
        {
            name: "nil payment",
            payment: nil,
            wantErr: ErrNilPayment,
        },
        {
            name: "successful payment",
            payment: &Payment{Amount: 100, Balance: 1000},
            wantErr: nil,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ProcessPayment(tt.payment)
            if !errors.Is(err, tt.wantErr) {
                t.Errorf("ProcessPayment() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### 4. 状态转换测试

测试对象在不同状态下的行为。

```go
func TestOrderStateTransition(t *testing.T) {
    tests := []struct {
        name        string
        initialState OrderState
        action      string
        wantState   OrderState
        wantErr     bool
    }{
        {
            name:        "pending to paid",
            initialState: OrderStatePending,
            action:      "pay",
            wantState:   OrderStatePaid,
            wantErr:     false,
        },
        {
            name:        "paid to shipped",
            initialState: OrderStatePaid,
            action:      "ship",
            wantState:   OrderStateShipped,
            wantErr:     false,
        },
        {
            name:        "cannot pay twice",
            initialState: OrderStatePaid,
            action:      "pay",
            wantState:   OrderStatePaid,
            wantErr:     true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            order := NewOrder(tt.initialState)
            err := order.ProcessAction(tt.action)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("ProcessAction() error = %v, wantErr %v", err, tt.wantErr)
            }
            
            if order.State() != tt.wantState {
                t.Errorf("State() = %v, want %v", order.State(), tt.wantState)
            }
        })
    }
}
```

## Mock 和 Stub 设计

### 1. 何时使用 Mock

- **外部依赖**: 数据库、网络请求、文件系统
- **慢操作**: 需要快速执行的测试
- **不确定行为**: 随机数、时间、并发
- **副作用**: 发送邮件、写入日志

### 2. Mock 设计原则

#### 原则 1: Mock 接口，不 Mock 具体类型

```go
// ✅ 好的设计
type UserRepository interface {
    GetUser(id int) (*User, error)
}

func TestUserService_GetUser(t *testing.T) {
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo)
    // ...
}

// ❌ 不好的设计
func TestUserService_GetUser(t *testing.T) {
    // 直接 mock 具体类型，耦合度高
}
```

#### 原则 2: 只 Mock 外部依赖

```go
// ✅ 好的设计：Mock 外部依赖
type EmailService interface {
    SendEmail(to string, subject string, body string) error
}

func TestOrderService_ProcessOrder(t *testing.T) {
    mockEmailService := &MockEmailService{}
    service := NewOrderService(mockEmailService)
    // ...
}

// ❌ 不好的设计：Mock 内部逻辑
func TestOrderService_CalculateTotal(t *testing.T) {
    // 不应该 Mock CalculateTotal，应该测试真实逻辑
}
```

#### 原则 3: 验证 Mock 调用

```go
func TestOrderService_ProcessOrder(t *testing.T) {
    mockEmailService := &MockEmailService{}
    service := NewOrderService(mockEmailService)
    
    order := &Order{ID: 1, UserEmail: "user@example.com"}
    err := service.ProcessOrder(order)
    
    // 验证方法被调用
    if !mockEmailService.SendEmailCalled {
        t.Error("SendEmail should be called")
    }
    
    // 验证调用参数
    if mockEmailService.SendEmailTo != "user@example.com" {
        t.Errorf("SendEmail to = %v, want %v", 
            mockEmailService.SendEmailTo, "user@example.com")
    }
}
```

### 3. 使用 testify/mock

```go
import "github.com/stretchr/testify/mock"

type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) GetUser(id int) (*User, error) {
    args := m.Called(id)
    return args.Get(0).(*User), args.Error(1)
}

func TestUserService_GetUser(t *testing.T) {
    mockRepo := new(MockUserRepository)
    mockRepo.On("GetUser", 1).Return(&User{ID: 1, Name: "John"}, nil)
    
    service := NewUserService(mockRepo)
    user, err := service.GetUser(1)
    
    assert.NoError(t, err)
    assert.Equal(t, "John", user.Name)
    mockRepo.AssertExpectations(t)
}
```

## 测试覆盖率

### 1. 覆盖率目标

- **关键路径**: 100% 覆盖率
- **一般代码**: 70-80% 覆盖率
- **工具代码**: 60-70% 覆盖率

### 2. 覆盖率检查

```bash
# 运行测试并生成覆盖率报告
go test -cover ./...

# 生成详细的覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 检查覆盖率阈值
go test -cover -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total
```

### 3. 覆盖率陷阱

**不要只追求覆盖率数字**：
- 100% 覆盖率不代表没有 bug
- 关注测试质量，不只是数量
- 测试关键路径和边界情况

## 测试组织

### 1. 测试文件组织

```
project/
├── user/
│   ├── user.go
│   ├── user_test.go        # 单元测试
│   └── user_integration_test.go  # 集成测试
├── order/
│   ├── order.go
│   └── order_test.go
└── internal/
    └── testutil/          # 测试工具
        ├── mock.go
        └── helpers.go
```

### 2. 测试辅助函数

```go
// testutil/helpers.go
package testutil

import (
    "testing"
    "time"
)

// AssertEqual 断言两个值相等
func AssertEqual(t *testing.T, got, want interface{}) {
    t.Helper()
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}

// WaitForCondition 等待条件满足
func WaitForCondition(t *testing.T, condition func() bool, timeout time.Duration) {
    t.Helper()
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        if condition() {
            return
        }
        time.Sleep(10 * time.Millisecond)
    }
    t.Fatal("condition not met within timeout")
}
```

## 常见测试模式

### 1. 表驱动测试

```go
func TestParseDate(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    time.Time
        wantErr bool
    }{
        {
            name:    "valid date",
            input:    "2024-01-01",
            want:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
            wantErr:  false,
        },
        {
            name:    "invalid date",
            input:    "invalid",
            want:     time.Time{},
            wantErr:  true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseDate(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("ParseDate() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if !got.Equal(tt.want) {
                t.Errorf("ParseDate() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### 2. 子测试 (Subtests)

```go
func TestUserValidation(t *testing.T) {
    t.Run("valid user", func(t *testing.T) {
        user := &User{Name: "John", Email: "john@example.com"}
        err := ValidateUser(user)
        assert.NoError(t, err)
    })
    
    t.Run("empty name", func(t *testing.T) {
        user := &User{Email: "john@example.com"}
        err := ValidateUser(user)
        assert.Error(t, err)
    })
    
    t.Run("invalid email", func(t *testing.T) {
        user := &User{Name: "John", Email: "invalid"}
        err := ValidateUser(user)
        assert.Error(t, err)
    })
}
```

### 3. 基准测试 (Benchmark)

```go
func BenchmarkCalculateTotal(b *testing.B) {
    items := []Item{
        {Price: 10.0, Quantity: 2},
        {Price: 20.0, Quantity: 1},
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        CalculateTotal(items)
    }
}
```

## 测试最佳实践

### 1. 一个测试一个断言

```go
// ✅ 好的设计
func TestUser_GetFullName(t *testing.T) {
    user := &User{FirstName: "John", LastName: "Doe"}
    got := user.GetFullName()
    want := "John Doe"
    assert.Equal(t, want, got)
}

// ❌ 不好的设计：多个断言
func TestUser(t *testing.T) {
    user := &User{FirstName: "John", LastName: "Doe"}
    assert.Equal(t, "John", user.FirstName)
    assert.Equal(t, "Doe", user.LastName)
    assert.Equal(t, "John Doe", user.GetFullName())
}
```

### 2. 测试应该独立

```go
// ✅ 好的设计：每个测试独立
func TestUser_Create(t *testing.T) {
    user := CreateUser("John")
    assert.NotNil(t, user)
}

func TestUser_Update(t *testing.T) {
    user := CreateUser("John")
    user.UpdateName("Jane")
    assert.Equal(t, "Jane", user.Name)
}

// ❌ 不好的设计：测试之间依赖
var globalUser *User

func TestUser_Create(t *testing.T) {
    globalUser = CreateUser("John")
}

func TestUser_Update(t *testing.T) {
    // 依赖 globalUser，测试不独立
    globalUser.UpdateName("Jane")
}
```

### 3. 使用测试辅助函数

```go
func createTestUser(t *testing.T, name string) *User {
    t.Helper()
    user, err := NewUser(name)
    if err != nil {
        t.Fatalf("failed to create user: %v", err)
    }
    return user
}

func TestUserService(t *testing.T) {
    user := createTestUser(t, "John")
    // 使用 user...
}
```

## 测试检查清单

### 设计阶段
- [ ] 代码是否便于测试？
- [ ] 依赖是否可以通过接口注入？
- [ ] 是否有清晰的职责划分？

### 编写阶段
- [ ] 测试命名是否清晰？
- [ ] 是否使用了 AAA 模式？
- [ ] 是否覆盖了正常路径？
- [ ] 是否覆盖了错误路径？
- [ ] 是否覆盖了边界情况？
- [ ] Mock 使用是否合理？

### 维护阶段
- [ ] 测试是否独立？
- [ ] 测试是否快速？
- [ ] 测试是否稳定？
- [ ] 覆盖率是否合理？

## 思考记录

> 在这里记录你的单元测试设计经验和思考...
