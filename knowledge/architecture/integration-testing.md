# 集成测试设计

集成测试验证多个组件协同工作的正确性，是保证系统整体质量的重要环节。

## 集成测试 vs 单元测试

| 特性 | 单元测试 | 集成测试 |
|------|---------|---------|
| **范围** | 单个函数/类 | 多个组件 |
| **速度** | 快（毫秒级） | 慢（秒级） |
| **依赖** | Mock/Stub | 真实依赖 |
| **隔离** | 完全隔离 | 部分隔离 |
| **目标** | 验证逻辑 | 验证交互 |

## 集成测试策略

### 1. 大爆炸集成 (Big Bang)

所有组件一次性集成测试。

**优点**：
- 快速验证整体功能
- 适合小型系统

**缺点**：
- 难以定位问题
- 测试复杂

### 2. 自顶向下集成 (Top-Down)

从顶层组件开始，逐步集成下层组件。

**优点**：
- 早期验证主要功能
- 问题定位相对容易

**缺点**：
- 需要大量 Stub
- 底层组件测试较晚

### 3. 自底向上集成 (Bottom-Up)

从底层组件开始，逐步集成上层组件。

**优点**：
- 底层组件充分测试
- 不需要 Stub

**缺点**：
- 主要功能验证较晚
- 需要大量驱动

### 4. 增量集成 (Incremental)

逐步增加组件，每次只集成一个或几个。

**优点**：
- 问题定位容易
- 风险可控

**缺点**：
- 需要更多测试用例
- 测试时间较长

## 集成测试设计

### 1. 测试环境准备

#### 使用 Docker Compose

```yaml
# docker-compose.test.yml
version: '3.8'
services:
  postgres:
    image: postgres:14
    environment:
      POSTGRES_DB: testdb
      POSTGRES_USER: testuser
      POSTGRES_PASSWORD: testpass
    ports:
      - "5432:5432"
  
  redis:
    image: redis:7
    ports:
      - "6379:6379"
```

#### 测试数据库管理

```go
// testutil/db.go
package testutil

import (
    "database/sql"
    "testing"
    _ "github.com/lib/pq"
)

func SetupTestDB(t *testing.T) *sql.DB {
    t.Helper()
    
    db, err := sql.Open("postgres", "postgres://testuser:testpass@localhost/testdb?sslmode=disable")
    if err != nil {
        t.Fatalf("failed to connect to test database: %v", err)
    }
    
    // 运行迁移
    runMigrations(t, db)
    
    // 清理函数
    t.Cleanup(func() {
        cleanupDB(t, db)
        db.Close()
    })
    
    return db
}

func runMigrations(t *testing.T, db *sql.DB) {
    // 执行数据库迁移
}

func cleanupDB(t *testing.T, db *sql.DB) {
    // 清理测试数据
    db.Exec("TRUNCATE TABLE users, orders CASCADE")
}
```

### 2. 测试数据管理

#### 使用 Fixtures

```go
// testutil/fixtures.go
package testutil

type Fixtures struct {
    Users []*User
    Orders []*Order
}

func LoadFixtures(t *testing.T, db *sql.DB) *Fixtures {
    t.Helper()
    
    users := []*User{
        {ID: 1, Name: "John", Email: "john@example.com"},
        {ID: 2, Name: "Jane", Email: "jane@example.com"},
    }
    
    orders := []*Order{
        {ID: 1, UserID: 1, Amount: 100.0},
        {ID: 2, UserID: 2, Amount: 200.0},
    }
    
    // 插入测试数据
    for _, user := range users {
        insertUser(t, db, user)
    }
    
    for _, order := range orders {
        insertOrder(t, db, order)
    }
    
    return &Fixtures{
        Users: users,
        Orders: orders,
    }
}
```

#### 使用事务回滚

```go
func TestOrderService_CreateOrder(t *testing.T) {
    db := SetupTestDB(t)
    tx, err := db.Begin()
    require.NoError(t, err)
    
    // 使用事务进行测试
    service := NewOrderService(tx)
    order, err := service.CreateOrder(&CreateOrderRequest{
        UserID: 1,
        Amount: 100.0,
    })
    
    assert.NoError(t, err)
    assert.NotNil(t, order)
    
    // 回滚，不提交
    tx.Rollback()
}
```

### 3. API 集成测试

#### HTTP 测试

```go
func TestUserAPI_CreateUser(t *testing.T) {
    // 准备测试环境
    db := SetupTestDB(t)
    router := setupRouter(db)
    
    // 准备请求
    reqBody := `{"name": "John", "email": "john@example.com"}`
    req := httptest.NewRequest("POST", "/api/users", strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    
    // 执行请求
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    // 验证响应
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response UserResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    assert.Equal(t, "John", response.Name)
}
```

#### 使用 Testify Suite

```go
type UserAPITestSuite struct {
    suite.Suite
    db     *sql.DB
    router *gin.Engine
}

func (s *UserAPITestSuite) SetupSuite() {
    s.db = SetupTestDB(s.T())
    s.router = setupRouter(s.db)
}

func (s *UserAPITestSuite) TearDownSuite() {
    s.db.Close()
}

func (s *UserAPITestSuite) TestCreateUser() {
    reqBody := `{"name": "John", "email": "john@example.com"}`
    req := httptest.NewRequest("POST", "/api/users", strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    s.router.ServeHTTP(w, req)
    
    s.Equal(http.StatusCreated, w.Code)
}

func TestUserAPITestSuite(t *testing.T) {
    suite.Run(t, new(UserAPITestSuite))
}
```

### 4. 数据库集成测试

```go
func TestUserRepository_Create(t *testing.T) {
    db := SetupTestDB(t)
    repo := NewUserRepository(db)
    
    user := &User{
        Name:  "John",
        Email: "john@example.com",
    }
    
    err := repo.Create(user)
    assert.NoError(t, err)
    assert.NotZero(t, user.ID)
    
    // 验证数据已保存
    found, err := repo.GetByID(user.ID)
    assert.NoError(t, err)
    assert.Equal(t, user.Name, found.Name)
    assert.Equal(t, user.Email, found.Email)
}
```

### 5. 外部服务集成测试

#### 使用 Test Containers

```go
import (
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func TestWithPostgres(t *testing.T) {
    ctx := context.Background()
    
    req := testcontainers.ContainerRequest{
        Image:        "postgres:14",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_DB":       "testdb",
            "POSTGRES_USER":     "testuser",
            "POSTGRES_PASSWORD": "testpass",
        },
        WaitingFor: wait.ForLog("database system is ready to accept connections"),
    }
    
    postgresC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    require.NoError(t, err)
    defer postgresC.Terminate(ctx)
    
    // 使用容器中的数据库进行测试
    host, _ := postgresC.Host(ctx)
    port, _ := postgresC.MappedPort(ctx, "5432")
    dsn := fmt.Sprintf("postgres://testuser:testpass@%s:%s/testdb?sslmode=disable", host, port.Port())
    
    db, err := sql.Open("postgres", dsn)
    require.NoError(t, err)
    defer db.Close()
    
    // 执行测试...
}
```

## 集成测试最佳实践

### 1. 测试隔离

- 每个测试使用独立的数据
- 测试之间不共享状态
- 使用事务或清理函数

### 2. 测试速度

- 使用内存数据库（如 SQLite）
- 并行执行独立测试
- 避免不必要的等待

### 3. 测试稳定性

- 使用重试机制
- 处理时间相关的测试
- 避免依赖外部服务

### 4. 测试数据管理

- 使用 Fixtures
- 自动清理测试数据
- 避免硬编码数据

## 集成测试检查清单

### 准备阶段
- [ ] 测试环境是否配置好？
- [ ] 测试数据是否准备好？
- [ ] 依赖服务是否可用？

### 编写阶段
- [ ] 是否测试了组件交互？
- [ ] 是否覆盖了主要流程？
- [ ] 是否测试了错误场景？

### 执行阶段
- [ ] 测试是否独立？
- [ ] 测试是否稳定？
- [ ] 测试是否快速？

## 思考记录

> 在这里记录你的集成测试设计经验和思考...
