# 重构技巧

重构是在不改变软件外部行为的前提下，改善代码内部结构的过程。

## 重构的目的

1. **提高代码质量** - 改善代码结构
2. **降低复杂度** - 简化代码逻辑
3. **提高可维护性** - 便于理解和修改
4. **减少技术债务** - 消除代码坏味道
5. **提高可扩展性** - 便于添加新功能

## 重构原则

### 1. 小步重构

- **每次只改一点**
- **频繁提交**
- **保持代码可运行**

### 2. 测试保障

- **重构前确保有测试**
- **重构后测试通过**
- **利用测试发现回归**

### 3. 保持行为不变

- **不改变外部接口**
- **不改变功能行为**
- **只改善内部结构**

## 代码坏味道

### 1. 长函数 (Long Method)

**症状**: 函数过长，难以理解

**重构方法**: 提取函数 (Extract Method)

```go
// ❌ 重构前
func ProcessOrder(order *Order) error {
    // 验证订单
    if order.Amount <= 0 {
        return errors.New("invalid amount")
    }
    if order.UserID <= 0 {
        return errors.New("invalid user id")
    }
    
    // 计算价格
    total := order.Amount
    if order.Discount > 0 {
        total = total * (1 - order.Discount)
    }
    if order.Tax > 0 {
        total = total * (1 + order.Tax)
    }
    
    // 保存订单
    // ...
}

// ✅ 重构后
func ProcessOrder(order *Order) error {
    if err := ValidateOrder(order); err != nil {
        return err
    }
    
    total := CalculateTotal(order)
    order.Total = total
    
    return SaveOrder(order)
}

func ValidateOrder(order *Order) error {
    if order.Amount <= 0 {
        return errors.New("invalid amount")
    }
    if order.UserID <= 0 {
        return errors.New("invalid user id")
    }
    return nil
}

func CalculateTotal(order *Order) float64 {
    total := order.Amount
    if order.Discount > 0 {
        total = total * (1 - order.Discount)
    }
    if order.Tax > 0 {
        total = total * (1 + order.Tax)
    }
    return total
}
```

### 2. 大类 (Large Class)

**症状**: 类职责过多，方法过多

**重构方法**: 提取类 (Extract Class)

```go
// ❌ 重构前
type User struct {
    ID       int
    Name     string
    Email    string
    Password string
    // 用户管理方法
    // 订单管理方法
    // 支付管理方法
}

// ✅ 重构后
type User struct {
    ID    int
    Name  string
    Email string
}

type UserService struct {
    userRepo UserRepository
}

type OrderService struct {
    orderRepo OrderRepository
}

type PaymentService struct {
    paymentRepo PaymentRepository
}
```

### 3. 重复代码 (Duplicated Code)

**症状**: 相同或相似的代码出现在多个地方

**重构方法**: 提取函数 (Extract Method)

```go
// ❌ 重构前
func CreateUser(name, email string) error {
    if name == "" {
        return errors.New("name is required")
    }
    if email == "" {
        return errors.New("email is required")
    }
    // ...
}

func UpdateUser(id int, name, email string) error {
    if name == "" {
        return errors.New("name is required")
    }
    if email == "" {
        return errors.New("email is required")
    }
    // ...
}

// ✅ 重构后
func ValidateUserInput(name, email string) error {
    if name == "" {
        return errors.New("name is required")
    }
    if email == "" {
        return errors.New("email is required")
    }
    return nil
}

func CreateUser(name, email string) error {
    if err := ValidateUserInput(name, email); err != nil {
        return err
    }
    // ...
}

func UpdateUser(id int, name, email string) error {
    if err := ValidateUserInput(name, email); err != nil {
        return err
    }
    // ...
}
```

### 4. 长参数列表 (Long Parameter List)

**症状**: 函数参数过多

**重构方法**: 引入参数对象 (Introduce Parameter Object)

```go
// ❌ 重构前
func CreateOrder(userID int, productID int, quantity int, price float64, discount float64, tax float64) error {
    // ...
}

// ✅ 重构后
type CreateOrderRequest struct {
    UserID    int
    ProductID int
    Quantity  int
    Price     float64
    Discount  float64
    Tax       float64
}

func CreateOrder(req *CreateOrderRequest) error {
    // ...
}
```

### 5. 数据泥团 (Data Clumps)

**症状**: 总是同时出现的数据

**重构方法**: 提取类 (Extract Class)

```go
// ❌ 重构前
func CalculateDistance(x1, y1, x2, y2 float64) float64 {
    // ...
}

// ✅ 重构后
type Point struct {
    X float64
    Y float64
}

func CalculateDistance(p1, p2 Point) float64 {
    // ...
}
```

### 6. 临时字段 (Temporary Field)

**症状**: 对象中某些字段只在特定情况下使用

**重构方法**: 提取类 (Extract Class)

```go
// ❌ 重构前
type Order struct {
    ID        int
    UserID    int
    Amount    float64
    // 临时字段，只在计算时使用
    Discount  float64
    Tax       float64
    Total     float64
}

// ✅ 重构后
type Order struct {
    ID     int
    UserID int
    Amount float64
}

type OrderCalculator struct {
    Discount float64
    Tax      float64
}

func (c *OrderCalculator) CalculateTotal(order *Order) float64 {
    total := order.Amount
    if c.Discount > 0 {
        total = total * (1 - c.Discount)
    }
    if c.Tax > 0 {
        total = total * (1 + c.Tax)
    }
    return total
}
```

## 常见重构技巧

### 1. 提取函数 (Extract Method)

将一段代码提取为独立函数。

**适用场景**:
- 函数过长
- 代码重复
- 逻辑复杂

### 2. 内联函数 (Inline Method)

将函数调用替换为函数体。

**适用场景**:
- 函数体简单
- 函数调用开销大
- 提高可读性

### 3. 提取变量 (Extract Variable)

将复杂表达式提取为变量。

**适用场景**:
- 表达式复杂
- 提高可读性
- 便于调试

### 4. 重命名 (Rename)

重命名变量、函数、类等。

**适用场景**:
- 名称不清晰
- 名称不准确
- 提高可读性

### 5. 移动方法 (Move Method)

将方法移动到更合适的类。

**适用场景**:
- 方法使用其他类的数据更多
- 改善类的职责划分

### 6. 提取接口 (Extract Interface)

提取接口，提高灵活性。

**适用场景**:
- 需要多态
- 需要解耦
- 需要测试

## 重构流程

### 1. 识别坏味道

- 阅读代码
- 识别问题
- 确定优先级

### 2. 编写测试

- 确保有测试覆盖
- 测试通过
- 作为安全保障

### 3. 小步重构

- 选择重构方法
- 执行重构
- 运行测试

### 4. 提交代码

- 提交小步改动
- 编写清晰的提交信息
- 保持代码可运行

## 重构检查清单

### 重构前
- [ ] 是否有测试覆盖？
- [ ] 是否理解代码？
- [ ] 是否确定重构方法？

### 重构中
- [ ] 是否小步重构？
- [ ] 测试是否通过？
- [ ] 是否保持行为不变？

### 重构后
- [ ] 代码是否改善？
- [ ] 测试是否通过？
- [ ] 是否引入新问题？

## 思考记录

> 在这里记录你的重构经验和思考...
