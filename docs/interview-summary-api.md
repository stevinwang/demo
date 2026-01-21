## Interview Summary API 文档（MVP 版本）

> 面向前端开发的接口说明文档，仅覆盖当前已实现的极简 MVP 能力。

---

## 1. 基本信息

- **Base URL（本地开发）**：`http://localhost:8080`
- **接口前缀**：当前唯一业务接口为 `/api/analyze`
- **内容类型**：
  - 请求头：`Content-Type: application/json`
  - 响应头：`Content-Type: application/json; charset=utf-8`
- **认证**：MVP 阶段**无需认证**，不需要携带 Token

---

## 2. 接口一览

- **分析面试 transcript**：`POST /api/analyze`

---

## 3. 接口详情

### 3.1 分析面试 transcript

- **URL**：`POST /api/analyze`
- **功能**：  
  输入一份面试文字稿（transcript），返回高亮点、低亮点和关键实体的结构化结果。  
  当前为占位实现，但**字段结构稳定**，可直接用于前端开发和展示。

#### 3.1.1 请求

- **HTTP 方法**：`POST`
- **Headers**：
  - `Content-Type: application/json`

- **Request Body**

```json
{
  "transcript": "这里是完整的面试文字稿"
}
```

- **字段说明**：
  - **`transcript`** (string, required)：面试完整文字稿（可以是多行文本）

- **参数校验行为（当前实现）**：
  - 如果 `transcript` 为空字符串，后端会返回一个**空结果**（三个列表都是空），不会返回 4xx 错误。

#### 3.1.2 成功响应

- **HTTP 状态码**：`200 OK`
- **响应体结构**：

```json
{
  "highlights": [
    {
      "summary": "string",
      "evidence": "string（可选）"
    }
  ],
  "lowlights": [
    {
      "summary": "string",
      "risk_level": "string（可选，low/medium/high 之一或为空）",
      "evidence": "string（可选）"
    }
  ],
  "entities": [
    {
      "type": "string（person/organization/role/project/technology/other）",
      "name": "string",
      "context": "string（可选）"
    }
  ]
}
```

- **字段说明**：

  - **`highlights`**：数组，每一项表示一个高亮点
    - **`summary`** (string)：一句话总结
    - **`evidence`** (string, optional)：来自原文的支持性引用（可能为空）

  - **`lowlights`**：数组，每一项表示一个低亮点/风险点
    - **`summary`** (string)：一句话总结
    - **`risk_level`** (string, optional)：风险等级，可选值建议视为 `low | medium | high`（当前 MVP 可能统一用 `"medium"`）
    - **`evidence`** (string, optional)：来自原文的支持性引用（可能为空）

  - **`entities`**：数组，每一项表示一个关键实体
    - **`type`** (string)：实体类型，取值约定为：
      - `"person"`：人物
      - `"organization"`：公司/组织
      - `"role"`：职位角色
      - `"project"`：项目名称
      - `"technology"`：技术名
      - `"other"`：其它无法明确归类的实体
    - **`name`** (string)：实体名称
    - **`context`** (string, optional)：与该实体相关的一小段上下文说明（可能为空）

- **示例响应（当前占位逻辑返回的典型形态）**：

```json
{
  "highlights": [
    {
      "summary": "Candidate shows strong ownership mindset.",
      "evidence": "Sample highlight based on the interview transcript."
    }
  ],
  "lowlights": [
    {
      "summary": "Limited experience with large-scale distributed systems.",
      "risk_level": "medium",
      "evidence": "Sample lowlight for MVP placeholder."
    }
  ],
  "entities": [
    {
      "type": "person",
      "name": "Candidate",
      "context": "Primary interviewee mentioned throughout the transcript."
    },
    {
      "type": "organization",
      "name": "ExampleCorp",
      "context": "Previous employer referenced as a sample entity."
    }
  ]
}
```

> **前端使用建议（MVP 阶段）**：  
> - 直接把 `highlights` / `lowlights` / `entities` 渲染为三个区块的列表即可，不需要对内容做复杂校验。  
> - 字段缺失情况：当前实现保证三个字段都会存在并且是数组（即使为空数组），前端可以放心按数组处理。

#### 3.1.3 失败响应（当前实际行为）

- **方法不允许**：
  - 情况：使用非 `POST` 方法访问 `/api/analyze`
  - 返回：`405 Method Not Allowed`，无 JSON body（前端可以忽略此类情况，只需确保用 POST）

- **请求体解析失败**：
  - 情况：请求体不是合法 JSON、或 Body 读取失败
  - 返回：`400 Bad Request`，无结构化错误 JSON（后续版本可能会统一成标准错误格式）

- **服务器内部错误**：
  - 情况：编码结果 JSON 时失败（极少见）
  - 返回：`500 Internal Server Error`，无结构化错误 JSON

> **前端最简单的错误处理建议**：  
> - 如果 HTTP status 不是 `200`，直接视为“请求失败”，在页面上显示一条通用错误提示（例如“分析失败，请稍后重试”即可），暂时不依赖后端返回的错误 JSON 结构。

---

## 4. 前端对接小抄

- **请求伪代码（以 `fetch` 为例）**：

```js
async function analyzeTranscript(transcript) {
  const res = await fetch('/api/analyze', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({ transcript })
  });

  if (!res.ok) {
    // 简单错误处理
    throw new Error('Analyze request failed with status ' + res.status);
  }

  const data = await res.json();
  // data = { highlights: [...], lowlights: [...], entities: [...] }
  return data;
}
```

- **前端需要保证的唯一约束**：
  - `transcript` 为字符串（可以为空，但为空时返回的三个数组也会是空）

