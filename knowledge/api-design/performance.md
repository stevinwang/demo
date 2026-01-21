# API 性能优化

API 性能直接影响用户体验和系统成本，性能优化是 API 设计的重要方面。

## 性能指标

### 1. 响应时间（Latency）
- **P50**: 中位数响应时间
- **P95**: 95% 请求的响应时间
- **P99**: 99% 请求的响应时间
- **P999**: 99.9% 请求的响应时间

### 2. 吞吐量（Throughput）
- **QPS**: 每秒查询数
- **TPS**: 每秒事务数
- **RPS**: 每秒请求数

### 3. 并发能力
- 支持的并发连接数
- 支持的并发请求数

## 优化策略

### 1. 数据库优化

#### 索引优化
```sql
-- 为常用查询字段创建索引
CREATE INDEX idx_user_email ON users(email);
CREATE INDEX idx_order_user_id ON orders(user_id);
```

#### 查询优化
- 避免 N+1 查询
- 使用批量查询
- 使用分页
- 只查询需要的字段

#### 连接池
```go
// 配置数据库连接池
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### 2. 缓存策略

#### 缓存层级
- **浏览器缓存**: 静态资源
- **CDN 缓存**: 内容分发
- **应用缓存**: 内存缓存（Redis）
- **数据库缓存**: 查询结果缓存

#### 缓存策略
- **Cache-Aside**: 应用负责缓存
- **Read-Through**: 缓存负责读取
- **Write-Through**: 同时写入缓存和数据库
- **Write-Behind**: 先写缓存，异步写数据库

#### 缓存示例
```go
// 使用 Redis 缓存
func GetUser(id int) (*User, error) {
    // 先查缓存
    if user := cache.Get(fmt.Sprintf("user:%d", id)); user != nil {
        return user.(*User), nil
    }
    
    // 查数据库
    user, err := db.GetUser(id)
    if err != nil {
        return nil, err
    }
    
    // 写入缓存
    cache.Set(fmt.Sprintf("user:%d", id), user, 5*time.Minute)
    return user, nil
}
```

### 3. 分页和字段选择

#### 分页
```
GET /users?page=1&limit=20
```

**响应**：
```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 1000,
    "hasNext": true
  }
}
```

#### 字段选择
```
GET /users?fields=id,name,email
```

**优点**：
- 减少数据传输
- 提高响应速度
- 降低带宽成本

### 4. 压缩响应

#### Gzip 压缩
```
Content-Encoding: gzip
```

**配置**：
```go
// 使用 gzip 压缩响应
func gzipHandler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
            w.Header().Set("Content-Encoding", "gzip")
            gz := gzip.NewWriter(w)
            defer gz.Close()
            next.ServeHTTP(gzipResponseWriter{Writer: gz, ResponseWriter: w}, r)
        } else {
            next.ServeHTTP(w, r)
        }
    })
}
```

### 5. 异步处理

#### 长时间任务
```
POST /tasks
{
  "type": "generate_report",
  "params": {...}
}

Response:
{
  "taskId": "123",
  "status": "pending"
}

GET /tasks/123
Response:
{
  "taskId": "123",
  "status": "completed",
  "result": {...}
}
```

#### 消息队列
```go
// 使用消息队列处理异步任务
func CreateOrder(order *Order) error {
    // 创建订单
    if err := db.CreateOrder(order); err != nil {
        return err
    }
    
    // 发送到消息队列
    queue.Publish("order.created", order)
    return nil
}
```

### 6. 批量操作

#### 批量创建
```
POST /users/batch
{
  "users": [
    {"name": "User 1", "email": "user1@example.com"},
    {"name": "User 2", "email": "user2@example.com"}
  ]
}
```

#### 批量查询
```
GET /users?ids=1,2,3,4,5
```

### 7. 数据库读写分离

#### 主从复制
```go
// 读操作使用从库
func GetUser(id int) (*User, error) {
    return slaveDB.GetUser(id)
}

// 写操作使用主库
func CreateUser(user *User) error {
    return masterDB.CreateUser(user)
}
```

## 性能监控

### 1. 关键指标监控

**响应时间**：
- P50, P95, P99, P999
- 平均响应时间
- 最大响应时间

**吞吐量**：
- QPS/TPS
- 并发请求数
- 请求成功率

**资源使用**：
- CPU 使用率
- 内存使用率
- 数据库连接数
- 网络带宽

### 2. 性能分析工具

**APM 工具**：
- New Relic
- Datadog
- AppDynamics

**Profiling 工具**：
- Go pprof
- Java JProfiler
- Python cProfile

### 3. 性能测试

**压力测试**：
- 测试系统极限
- 找出性能瓶颈

**负载测试**：
- 测试正常负载下的表现
- 验证性能指标

## 性能优化检查清单

### 数据库
- [ ] 创建了必要的索引
- [ ] 优化了查询语句
- [ ] 配置了连接池
- [ ] 实现了读写分离

### 缓存
- [ ] 实现了缓存策略
- [ ] 设置了合理的过期时间
- [ ] 处理了缓存失效
- [ ] 监控了缓存命中率

### API 设计
- [ ] 实现了分页
- [ ] 支持字段选择
- [ ] 使用了压缩
- [ ] 实现了批量操作

### 异步处理
- [ ] 长时间任务异步化
- [ ] 使用了消息队列
- [ ] 实现了任务状态查询

### 监控
- [ ] 监控了响应时间
- [ ] 监控了吞吐量
- [ ] 监控了资源使用
- [ ] 设置了性能告警

## 思考记录

> 在这里记录你的 API 性能优化经验和思考...
