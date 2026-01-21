# 知识库索引

快速查找知识库中的所有文档。每个条目包含标题、路径和简要摘要。

## 📋 目录

- [系统设计](#系统设计)
- [需求分析](#需求分析)
- [API 设计](#api-设计)
- [架构设计](#架构设计)
- [编程风格](#编程风格)
- [最佳实践](#最佳实践)
- [数据结构与算法](#数据结构与算法)

---

## 系统设计

### [系统设计原则](./system-design/principles.md)
**摘要**: 系统设计的核心原则，包括可扩展性、可靠性、性能和可用性。涵盖微服务架构、事件驱动架构、缓存策略等设计模式。

### [可扩展性设计](./system-design/scalability.md)
**摘要**: 水平扩展 vs 垂直扩展，无状态设计，数据分片，读写分离，负载均衡策略和算法。

### [可靠性设计](./system-design/reliability.md)
**摘要**: 冗余设计、故障隔离、优雅降级、熔断器模式、降级策略、限流算法（令牌桶、漏桶、滑动窗口）、重试机制、超时控制。

### [性能优化](./system-design/performance.md)
**摘要**: 性能指标（延迟、吞吐量、资源利用率），缓存优化、数据库优化、异步处理、CDN和静态资源优化策略。

---

## 需求分析

### [需求分析速查](./requirements-analysis/quick-reference.md)
**摘要**: Cursor 需求分析速查模板，包含 JTBD 定义、灵魂三问、Pre-mortem 分析、MVP 设计完整模板和检查清单。

### [JTBD 方法](./requirements-analysis/jtbd.md)
**摘要**: Jobs To Be Done 方法详解，如何用一句话清晰定义需求，关注用户任务而非产品功能。

### [MVP 设计](./requirements-analysis/mvp-design.md)
**摘要**: 最小可行产品设计方法，核心假设验证、验证方式选择、成功标准定义、P0/P1/P2 优先级划分。

### [需求验证](./requirements-analysis/validation.md)
**摘要**: 需求验证方法（用户访谈、原型测试、数据验证、灰度发布）和验收标准（功能、性能、质量、用户体验）。

---

## API 设计

### [RESTful API 设计原则](./api-design/restful.md)
**摘要**: RESTful API 设计规范和最佳实践，包括资源设计、HTTP 方法使用、状态码规范、命名规范、请求响应设计。

### [API 版本管理](./api-design/versioning.md)
**摘要**: API 版本控制策略（URL、Header、查询参数），版本号规范，兼容/不兼容变更，版本生命周期管理。

### [API 安全设计](./api-design/security.md)
**摘要**: 认证方式（API Key、JWT、OAuth 2.0），授权设计（RBAC），数据加密，输入验证，限流和防护，安全 Header。

### [API 错误处理](./api-design/error-handling.md)
**摘要**: HTTP 状态码使用规范，标准错误响应格式，常见错误场景示例，错误代码规范，最佳实践。

### [API 性能优化](./api-design/performance.md)
**摘要**: 数据库优化、缓存策略、分页和字段选择、压缩响应、异步处理、批量操作、读写分离。

### [API 文档编写](./api-design/documentation.md)
**摘要**: API 文档类型（参考、指南、示例），OpenAPI/Swagger 规范，文档内容和结构，最佳实践。

---

## 架构设计

### [单元测试设计](./architecture/unit-testing.md)
**摘要**: FIRST 原则、AAA 模式，测试用例设计方法（等价类划分、边界值分析、错误场景、状态转换），Mock 设计原则，测试覆盖率策略。

### [集成测试设计](./architecture/integration-testing.md)
**摘要**: 集成测试策略（大爆炸、自顶向下、自底向上、增量），测试环境准备（Docker、数据库管理），API 和数据库集成测试。

### [架构评审](./architecture/architecture-review.md)
**摘要**: 架构评审类型和流程，评审检查清单（功能需求、非功能需求、技术选型、可扩展性、可维护性、性能、安全性），常见架构问题。

### [代码审查](./architecture/code-review.md)
**摘要**: 代码审查原则和最佳实践，审查检查清单（功能正确性、代码质量、设计质量、性能、安全性、测试、文档），常见审查问题。

### [重构技巧](./architecture/refactoring.md)
**摘要**: 重构原则，代码坏味道识别（长函数、大类、重复代码、长参数列表），常见重构技巧（提取函数、内联函数、重命名等）。

### [架构文档](./architecture/architecture-documentation.md)
**摘要**: 架构文档类型和结构，架构图类型（系统架构图、部署架构图、数据流图、时序图），文档工具和最佳实践。

### [技术选型](./architecture/technology-selection.md)
**摘要**: 技术选型原则（适用性、成熟度、团队能力、长期维护），选型流程（需求分析、技术调研、评估决策、验证），常见技术对比。

### [性能测试](./architecture/performance-testing.md)
**摘要**: 性能测试类型（负载、压力、容量、稳定性），性能指标（响应时间、吞吐量、并发数、资源使用率），测试工具和性能优化。

### [安全测试](./architecture/security-testing.md)
**摘要**: 安全测试类型（漏洞扫描、渗透测试、代码安全审计），常见安全漏洞（SQL 注入、XSS、CSRF），安全测试方法和工具。

---

## 编程风格

### [Go 语言编程风格](./coding-style/go-style.md)
**摘要**: Go 代码组织、命名规范（包名、变量、函数、常量、接口），代码风格（错误处理、注释、函数设计），最佳实践。

### [命名规范](./coding-style/naming-conventions.md)
**摘要**: 命名原则（清晰性、一致性、避免误导），不同语言的命名规范，命名模式（布尔值、集合、函数命名）。

### [代码组织](./coding-style/code-organization.md)
**摘要**: 标准 Go 项目结构，包设计原则（单一职责、依赖管理、可见性控制），文件组织，代码分层。

---

## 最佳实践

### [错误处理](./best-practices/error-handling.md)
**摘要**: 错误处理原则，Go 语言错误处理模式，自定义错误类型，错误检查，错误处理策略（立即返回、错误包装、错误日志）。

### [测试实践](./best-practices/testing.md)
**摘要**: 测试类型（单元测试、集成测试、E2E 测试），Go 测试规范，表驱动测试，测试原则（独立性、可重复性、可读性、覆盖率）。

### [文档编写](./best-practices/documentation.md)
**摘要**: 文档类型（代码注释、README、API 文档），Go 文档规范，文档编写原则（清晰性、完整性、及时性、可读性）。

---

## 数据结构与算法

### [数据结构学习笔记](./data-structures/notes.md)
**摘要**: 基础数据结构（栈、队列、链表、哈希表），高级数据结构（树、堆、图），复杂度分析（时间复杂度、空间复杂度）。

### [算法学习笔记](./algorithms/notes.md)
**摘要**: 排序算法（快速排序、归并排序、堆排序），搜索算法（二分查找、DFS、BFS），动态规划，贪心算法，字符串算法。

---

## 🔍 快速查找

### 按主题查找

**测试相关**:
- [单元测试设计](./architecture/unit-testing.md) - 如何设计高质量的单元测试
- [集成测试设计](./architecture/integration-testing.md) - 集成测试策略
- [性能测试](./architecture/performance-testing.md) - 性能测试方法
- [安全测试](./architecture/security-testing.md) - 安全测试方法
- [测试实践](./best-practices/testing.md) - 测试最佳实践

**API 相关**:
- [RESTful API 设计](./api-design/restful.md) - RESTful 设计原则
- [API 版本管理](./api-design/versioning.md) - 版本控制策略
- [API 安全](./api-design/security.md) - 安全设计
- [API 错误处理](./api-design/error-handling.md) - 错误处理设计
- [API 性能优化](./api-design/performance.md) - 性能优化策略

**系统可靠性**:
- [可靠性设计](./system-design/reliability.md) - 熔断、降级、限流
- [可扩展性设计](./system-design/scalability.md) - 扩展策略
- [性能优化](./system-design/performance.md) - 性能优化

**代码质量**:
- [代码审查](./architecture/code-review.md) - 代码审查实践
- [重构技巧](./architecture/refactoring.md) - 重构方法
- [Go 编程风格](./coding-style/go-style.md) - Go 代码规范

**需求与设计**:
- [需求分析速查](./requirements-analysis/quick-reference.md) - 需求分析模板
- [MVP 设计](./requirements-analysis/mvp-design.md) - MVP 设计方法
- [架构评审](./architecture/architecture-review.md) - 架构评审流程
- [技术选型](./architecture/technology-selection.md) - 技术选型方法

---

## 📝 使用说明

1. **快速查找**: 使用 `Cmd/Ctrl + F` 搜索关键词
2. **按分类浏览**: 根据主题分类查找相关文档
3. **查看摘要**: 每个文档都有简要摘要，帮助判断是否相关
4. **深入阅读**: 点击链接查看完整文档内容

---

*最后更新: 2024年*
