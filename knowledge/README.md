# Knowledge Base

这个目录用于存储系统设计思想、编程风格、最佳实践等知识内容。

## 📑 快速索引

**👉 [知识库索引 (INDEX.md)](./INDEX.md)** - 包含所有文档的标题和摘要，方便快速查找

## 目录结构

```
knowledge/
├── README.md                 # 本文件，目录说明
├── system-design/            # 系统设计相关
│   ├── principles.md         # 系统设计原则
│   ├── scalability.md       # 可扩展性设计
│   ├── reliability.md        # 可靠性设计
│   └── performance.md        # 性能优化
├── coding-style/             # 编程风格
│   ├── go-style.md           # Go 语言编程风格
│   ├── naming-conventions.md # 命名规范
│   └── code-organization.md  # 代码组织
├── best-practices/           # 最佳实践
│   ├── error-handling.md     # 错误处理
│   ├── testing.md            # 测试实践
│   └── documentation.md      # 文档编写
├── data-structures/          # 数据结构
│   └── notes.md              # 数据结构学习笔记
├── algorithms/               # 算法相关
│   └── notes.md              # 算法学习笔记
├── requirements-analysis/    # 需求分析
│   ├── README.md             # 需求分析目录说明
│   ├── quick-reference.md    # 需求分析速查（上下文模板 + 检查清单）
│   ├── jtbd.md               # JTBD 方法详解
│   ├── mvp-design.md         # MVP 设计方法
│   └── validation.md         # 需求验证和验收标准
├── api-design/                # API 设计
│   ├── README.md              # API 设计目录说明
│   ├── restful.md             # RESTful API 设计原则
│   ├── versioning.md          # API 版本管理
│   ├── security.md            # API 安全设计
│   ├── error-handling.md      # API 错误处理
│   ├── performance.md         # API 性能优化
│   └── documentation.md       # API 文档编写规范
└── architecture/              # 架构设计
    ├── README.md              # 架构设计目录说明
    ├── unit-testing.md        # 单元测试设计
    ├── integration-testing.md # 集成测试设计
    ├── architecture-review.md # 架构评审
    ├── code-review.md         # 代码审查
    ├── refactoring.md         # 重构技巧
    ├── architecture-documentation.md # 架构文档
    ├── technology-selection.md # 技术选型
    ├── performance-testing.md  # 性能测试
    └── security-testing.md    # 安全测试
```

## 使用说明

- 每个子目录可以包含多个 markdown 文件
- 使用清晰的标题和章节组织内容
- 可以添加代码示例和图表
- 定期更新和完善内容

## 内容分类

### 系统设计 (system-design/)
- 设计原则和模式
- 可扩展性、可靠性、性能优化
- 分布式系统设计
- 缓存、消息队列等组件设计

### 编程风格 (coding-style/)
- 语言特定的编程规范
- 命名约定
- 代码组织方式
- 代码审查要点

### 最佳实践 (best-practices/)
- 错误处理策略
- 测试方法论
- 文档编写规范
- 代码重构技巧

### 数据结构与算法 (data-structures/, algorithms/)
- 数据结构实现要点
- 算法复杂度分析
- 常见问题解决方案

### 需求分析 (requirements-analysis/)
- JTBD 方法：将模糊需求转化为清晰定义
- MVP 设计：最小可行产品设计方法
- 需求验证：需求验证和验收标准
- 速查模板：快速进行需求分析的检查清单

### API 设计 (api-design/)
- RESTful API 设计原则和最佳实践
- API 版本管理策略
- API 安全设计（认证、授权、加密）
- API 错误处理设计
- API 性能优化策略
- API 文档编写规范

### 架构设计 (architecture/)
- 单元测试设计：如何设计高质量的单元测试（测试用例设计方法、Mock设计、覆盖率）
- 集成测试设计：集成测试策略和设计方法
- 架构评审：架构评审流程和检查清单
- 代码审查：代码审查最佳实践和检查清单
- 重构技巧：重构方法和代码坏味道识别
- 架构文档：如何编写清晰的架构文档
- 技术选型：技术选型方法和原则
- 性能测试：性能测试策略和工具
- 安全测试：安全测试方法和常见漏洞防护
