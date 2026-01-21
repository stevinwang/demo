## Interview Summary MVP — 10 分钟粒度 ToDo 拆解

> 依据 `docs/interview-summary-requirements.md` 的「极简 10 分钟可运行版本」需求拆解。每条任务目标是 **~10 分钟内可完成/验证**。

---

## 1. 需求与范围确认（思考类）

1. [ ] 快速复盘 `interview-summary-requirements.md`，确认当前极简范围（单场面试 + 占位分析）是否满足本轮目标  
2. [ ] 写下当前版本**明确不做清单**（不做多轮聚合、不做权限、不做存储等），补充到需求文档或本 ToDo 文档  
3. [ ] 明确本轮只对「可运行性」负责，对「分析质量」暂不做评估  

---

## 2. 后端（Go）骨架与 API

> 这一部分在代码里已基本完成，可作为“已完成”勾选或复查。

4. [ ] 确认 `backend/go.mod` 模块名与本地路径、IDE 配置兼容  
5. [ ] 复查 `cmd/server/main.go`，确认：
   - [ ] `/api/analyze` 已注册  
   - [ ] 静态资源正确指向 `../frontend` 目录  
6. [ ] 复查 `internal/analysis/analyzer.go` 的 `Result/Highlight/Lowlight/Entity` 结构体是否与需求文档输出字段一致  
7. [ ] 复查 `internal/httpapi/handler.go`：
   - [ ] 支持 `POST /api/analyze`  
   - [ ] 入参 JSON 为 `{ "transcript": "..." }`  
   - [ ] 返回 JSON 为 `{ "highlights": [], "lowlights": [], "entities": [] }`  

---

## 3. 前端（Vue）极简页面

8. [ ] 打开 `frontend/index.html`，确认：
   - [ ] 使用 Vue 3 CDN（无需构建工具）  
   - [ ] 存在 `textarea` + `Analyze` 按钮 + 三块结果展示区域  
9. [ ] 在浏览器中手动验证：
   - [ ] 输入非空文本点击 Analyze 时会触发请求  
   - [ ] 空文本会显示错误提示而不是发请求  
10. [ ] 根据需要微调样式（可选，控制在 10 分钟内）：保证在 13~15 寸屏幕上读写体验 OK  

---

## 4. 端到端验证（可运行性）

11. [ ] 在本地启动后端：`cd backend && go run ./cmd/server`  
12. [ ] 浏览器访问 `http://localhost:8080/`，确认页面能正常加载  
13. [ ] 粘贴一小段“伪面试文本”，点击 Analyze，确认：
   - [ ] 网络请求成功（无 4xx/5xx）  
   - [ ] 页面三块区域都有对应的占位输出数据  
14. [ ] 尝试刷新、重复提交 2~3 次，确认没有明显 panic/崩溃  

---

## 5. 极简分析规则（可选增强，仍保持 10 分钟粒度）

> 在占位实现基础上做一点点“和文本相关”的增强，但不追求算法复杂度。

15. [ ] 在 `AnalyzeTranscript` 中加入 1 条简单规则：  
    - 例如：包含 `strong`/`good at` 的句子归入 `Highlights`  
16. [ ] 在 `AnalyzeTranscript` 中加入 1 条简单规则：  
    - 例如：包含 `weak`/`lack` 的句子归入 `Lowlights`  
17. [ ] 为 `Entities` 增加一个极简单的提取逻辑（如按大写开头单词组合），确保至少抓出 1~2 个“看起来像人名/公司名”的字符串  
18. [ ] 用同一份样例 transcript 回归测试，确认规则生效（列表内容和输入有一定相关性）  

---

## 6. 文档与后续规划

19. [ ] 在 `interview-summary-requirements.md` 中补一小节「当前实现状态」，简要记录：
    - [ ] 已完成的端到端能力  
    - [ ] 当前分析逻辑的简要说明（占位 + 简单规则）  
20. [ ] 在本 ToDo 文档底部新增「下一轮迭代候选项」列表，用于记录：
    - [ ] 替换为真实大模型调用  
    - [ ] 支持多场面试聚合  
    - [ ] 增加用户体系/存储等  

---

## 7. 下一轮迭代候选项（占位）

- [ ] 接入实际大模型或更智能的分析逻辑（保持与当前 `Result` 结构兼容）  
- [ ] 支持多场面试的汇总视图（按候选人聚合）  
- [ ] 增加登录/权限和数据存储，提升实用性  

