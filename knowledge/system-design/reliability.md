# 可靠性设计

## 可靠性原则

### 1. 冗余设计
- **多副本**: 数据和服务多副本部署
- **地理分布**: 跨地域部署，避免单点故障
- **备份策略**: 定期备份，多级备份

### 2. 故障隔离
- **服务隔离**: 避免故障传播
- **资源隔离**: CPU、内存、网络隔离
- **数据隔离**: 不同业务数据分离

### 3. 优雅降级
- **功能降级**: 非核心功能可关闭
- **性能降级**: 降低响应质量保证可用性
- **熔断机制**: 快速失败，避免雪崩

详细内容请参考：[熔断和降级设计](#熔断和降级)

### 4. 监控和告警
- **健康检查**: 定期检查服务状态
- **指标监控**: CPU、内存、QPS、错误率
- **日志收集**: 集中式日志管理
- **告警机制**: 及时发现问题

## 容错设计

### 1. 重试机制
- **指数退避**: 避免频繁重试
- **最大重试次数**: 防止无限重试
- **超时设置**: 避免长时间等待

### 2. 超时控制
- **连接超时**: 建立连接的时间限制
- **读取超时**: 读取数据的超时时间
- **写入超时**: 写入数据的超时时间

### 3. 限流和降级
- **限流算法**: 令牌桶、漏桶、滑动窗口
- **降级策略**: 返回缓存数据、默认值

详细内容请参考：[限流设计](#限流设计) 和 [熔断和降级](#熔断和降级)

## 数据一致性

### 1. CAP 理论
- **一致性 (Consistency)**
- **可用性 (Availability)**
- **分区容错性 (Partition tolerance)**

### 2. 一致性模型
- **强一致性**: 所有节点同时看到相同数据
- **最终一致性**: 最终所有节点数据一致
- **弱一致性**: 不保证一致性

### 3. 分布式事务
- **两阶段提交 (2PC)**
- **三阶段提交 (3PC)**
- **Saga 模式**
- **TCC 模式**

## 熔断和降级

熔断和降级是保证系统可靠性的重要手段，用于在系统出现故障或负载过高时保护系统。

### 1. 熔断器模式 (Circuit Breaker)

熔断器用于防止故障传播，当服务出现问题时快速失败，避免雪崩效应。

#### 熔断器状态

熔断器有三种状态：

1. **关闭 (Closed)**
   - 正常状态
   - 请求正常通过
   - 监控错误率

2. **打开 (Open)**
   - 故障状态
   - 请求直接失败，不调用下游服务
   - 设置超时时间，超时后进入半开状态

3. **半开 (Half-Open)**
   - 恢复测试状态
   - 允许少量请求通过
   - 根据结果决定进入关闭或打开状态

#### 熔断器参数

- **失败阈值**: 触发熔断的失败率或失败次数
- **超时时间**: 熔断持续时间
- **半开请求数**: 半开状态下允许的请求数
- **成功阈值**: 半开状态下恢复的阈值

#### Go 实现示例

```go
type CircuitBreaker struct {
    maxFailures   int
    timeout       time.Duration
    failures      int
    lastFailTime  time.Time
    state         State // Closed, Open, HalfOpen
    mutex         sync.RWMutex
}

type State int

const (
    StateClosed State = iota
    StateOpen
    StateHalfOpen
)

func (cb *CircuitBreaker) Call(fn func() error) error {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    // 检查状态
    if cb.state == StateOpen {
        if time.Since(cb.lastFailTime) > cb.timeout {
            cb.state = StateHalfOpen
            cb.failures = 0
        } else {
            return ErrCircuitBreakerOpen
        }
    }
    
    // 执行函数
    err := fn()
    
    if err != nil {
        cb.failures++
        cb.lastFailTime = time.Now()
        
        if cb.failures >= cb.maxFailures {
            cb.state = StateOpen
        }
        return err
    }
    
    // 成功
    if cb.state == StateHalfOpen {
        cb.state = StateClosed
    }
    cb.failures = 0
    return nil
}
```

#### 使用 Hystrix 库

```go
import "github.com/afex/hystrix-go/hystrix"

// 配置熔断器
hystrix.ConfigureCommand("my_command", hystrix.CommandConfig{
    Timeout:               1000,  // 超时时间（毫秒）
    MaxConcurrentRequests: 100,   // 最大并发请求数
    RequestVolumeThreshold: 10,   // 请求量阈值
    SleepWindow:           5000,  // 熔断持续时间（毫秒）
    ErrorPercentThreshold: 50,    // 错误率阈值（%）
})

// 使用熔断器
err := hystrix.Do("my_command", func() error {
    // 调用下游服务
    return callDownstreamService()
}, nil)
```

### 2. 降级策略 (Degradation)

降级是在系统负载过高或出现故障时，降低服务质量的策略。

#### 降级类型

##### 1. 功能降级

关闭非核心功能，保证核心功能可用。

**示例**：
```go
type Service struct {
    featureFlags map[string]bool
}

func (s *Service) ProcessRequest(req *Request) (*Response, error) {
    // 核心功能
    result := s.processCore(req)
    
    // 非核心功能（可降级）
    if s.featureFlags["recommendation"] {
        result.Recommendations = s.getRecommendations(req)
    }
    
    // 非核心功能（可降级）
    if s.featureFlags["analytics"] {
        s.trackAnalytics(req)
    }
    
    return result, nil
}
```

##### 2. 性能降级

降低响应质量，保证响应速度。

**示例**：
```go
func (s *Service) GetUserProfile(userID int) (*Profile, error) {
    // 检查系统负载
    if s.getSystemLoad() > 0.8 {
        // 高负载时返回简化数据
        return s.getSimpleProfile(userID)
    }
    
    // 正常负载时返回完整数据
    return s.getFullProfile(userID)
}
```

##### 3. 数据降级

返回缓存数据或默认数据。

**示例**：
```go
func (s *Service) GetProductInfo(productID int) (*Product, error) {
    // 尝试从数据库获取
    product, err := s.db.GetProduct(productID)
    if err == nil {
        return product, nil
    }
    
    // 数据库失败，尝试缓存
    product, err = s.cache.GetProduct(productID)
    if err == nil {
        return product, nil
    }
    
    // 缓存也失败，返回默认数据
    return s.getDefaultProduct(productID), nil
}
```

#### 降级策略设计

##### 1. 多级降级

```go
type DegradationLevel int

const (
    LevelNormal DegradationLevel = iota
    LevelLight
    LevelMedium
    LevelHeavy
)

func (s *Service) ProcessWithDegradation(req *Request) (*Response, error) {
    level := s.getDegradationLevel()
    
    switch level {
    case LevelNormal:
        return s.processFull(req)
    case LevelLight:
        return s.processLight(req) // 关闭部分功能
    case LevelMedium:
        return s.processMedium(req) // 关闭更多功能
    case LevelHeavy:
        return s.processHeavy(req) // 只保留核心功能
    }
}
```

##### 2. 自动降级

根据系统指标自动触发降级。

```go
func (s *Service) autoDegrade() {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        // 检查系统指标
        cpuUsage := s.getCPUUsage()
        errorRate := s.getErrorRate()
        responseTime := s.getAvgResponseTime()
        
        // 自动降级条件
        if cpuUsage > 0.8 || errorRate > 0.1 || responseTime > 1000 {
            s.setDegradationLevel(LevelMedium)
        } else if cpuUsage > 0.6 || errorRate > 0.05 {
            s.setDegradationLevel(LevelLight)
        } else {
            s.setDegradationLevel(LevelNormal)
        }
    }
}
```

##### 3. 手动降级

提供管理接口，支持手动触发降级。

```go
// 管理接口
func (s *Service) SetDegradationLevel(level DegradationLevel) error {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    
    s.degradationLevel = level
    s.logger.Info("Degradation level changed", "level", level)
    return nil
}
```

### 3. 限流设计

限流是控制请求速率，防止系统过载的重要手段。

#### 限流算法

##### 1. 令牌桶 (Token Bucket)

```go
type TokenBucket struct {
    capacity     int           // 桶容量
    tokens       int           // 当前令牌数
    refillRate   int           // 每秒补充的令牌数
    lastRefill   time.Time
    mutex        sync.Mutex
}

func (tb *TokenBucket) Allow() bool {
    tb.mutex.Lock()
    defer tb.mutex.Unlock()
    
    // 补充令牌
    now := time.Now()
    elapsed := now.Sub(tb.lastRefill)
    tokensToAdd := int(elapsed.Seconds()) * tb.refillRate
    tb.tokens = min(tb.tokens+tokensToAdd, tb.capacity)
    tb.lastRefill = now
    
    // 检查是否有令牌
    if tb.tokens > 0 {
        tb.tokens--
        return true
    }
    return false
}
```

##### 2. 漏桶 (Leaky Bucket)

```go
type LeakyBucket struct {
    capacity     int           // 桶容量
    rate         int           // 每秒处理速率
    queue        chan struct{} // 请求队列
    lastLeak     time.Time
}

func (lb *LeakyBucket) Allow() bool {
    select {
    case lb.queue <- struct{}{}:
        return true
    default:
        return false // 队列满，拒绝请求
    }
}

func (lb *LeakyBucket) leak() {
    ticker := time.NewTicker(time.Second / time.Duration(lb.rate))
    defer ticker.Stop()
    
    for range ticker.C {
        select {
        case <-lb.queue:
            // 处理请求
        default:
            // 队列空
        }
    }
}
```

##### 3. 滑动窗口 (Sliding Window)

```go
type SlidingWindow struct {
    windowSize   time.Duration
    limit        int
    requests     []time.Time
    mutex        sync.Mutex
}

func (sw *SlidingWindow) Allow() bool {
    sw.mutex.Lock()
    defer sw.mutex.Unlock()
    
    now := time.Now()
    cutoff := now.Add(-sw.windowSize)
    
    // 移除过期请求
    validRequests := []time.Time{}
    for _, req := range sw.requests {
        if req.After(cutoff) {
            validRequests = append(validRequests, req)
        }
    }
    sw.requests = validRequests
    
    // 检查是否超过限制
    if len(sw.requests) >= sw.limit {
        return false
    }
    
    sw.requests = append(sw.requests, now)
    return true
}
```

#### 使用限流库

```go
import "golang.org/x/time/rate"

// 创建限流器：每秒10个请求，突发20个
limiter := rate.NewLimiter(10, 20)

// 使用限流器
if limiter.Allow() {
    // 处理请求
} else {
    // 拒绝请求
}
```

### 4. 熔断、降级、限流的关系

- **限流**: 控制请求速率，防止系统过载
- **熔断**: 快速失败，防止故障传播
- **降级**: 降低服务质量，保证核心功能

**组合使用**：
```
请求 → 限流 → 熔断检查 → 降级处理 → 业务逻辑
```

## 思考记录

> 在这里记录你的可靠性设计经验和思考...
