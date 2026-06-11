# HelloAgents-go

> 轻量级、模块化的 Go 语言 AI Agent 框架，基于 [jjyaoao/HelloAgents](https://github.com/jjyaoao/HelloAgents) 使用 Go 语言重新实现。

## 项目简介

本项目实现了一套完整的 AI Agent 框架，涵盖从 LLM 接入、Agent 推理、工具调用到记忆管理、RAG 检索的全链路能力。在框架基础上，实现了一个**天气查询 Agent HTTP 服务**作为落地示例。

## 框架架构

框架分为五层，从上到下依次依赖：

**第一层 · 示例层** `examples/`
基于框架实现的可运行演示，包括 SimpleAgent 对话、ReActAgent 工具调用、记忆系统、RAG 问答，以及本项目新增的天气查询 Agent HTTP 服务。

**第二层 · Agent 层** `pkg/agents/`
提供四种 Agent 实现：SimpleAgent（基础对话）、ReActAgent（工具调用推理循环）、ReflectionAgent（自我反思）、PlanAndSolveAgent（规划执行）。

**第三层 · 能力层**
- `pkg/tools/` — 工具系统：Tool 接口、Registry 注册表、Executor 执行器、内置工具
- `pkg/memory/` — 记忆系统：WorkingMemory、EpisodicMemory、SemanticMemory
- `pkg/rag/` — RAG 管道：文档加载、分块、向量化、检索、生成

**第四层 · 核心层** `pkg/core/`
- `llm/` — LLM Provider 接口，统一封装 OpenAI、DeepSeek、Qwen、Ollama 等
- `message/` — 消息类型定义
- `config/` — 配置管理
- `errors/` — 统一错误定义

**第五层 · 基础设施层**
- `pkg/protocols/mcp/` — MCP 协议支持
- `pkg/otel/` — OpenTelemetry 可观测性
- `pkg/context/` — 上下文工程（GSSC 流水线）

## 功能特性

- **多种 Agent 模式**
    - `SimpleAgent`：基础多轮对话，自动管理对话历史
    - `ReActAgent`：Reasoning + Acting 推理循环，支持工具调用
    - `ReflectionAgent`：带自我反思和改进能力
    - `PlanAndSolveAgent`：先规划再执行的复杂任务处理

- **工具系统**
    - 统一 `Tool` 接口，实现即可接入
    - 内置工具：计算器、终端命令执行
    - 支持 Function Calling 完整流程

- **记忆系统**
    - `WorkingMemory`：短期记忆，LRU + TTL + 重要性评分淘汰
    - `EpisodicMemory`：情景记忆，按时间和类型检索
    - `SemanticMemory`：语义记忆，实体关系图谱 + TF-IDF 检索

- **RAG 管道**
    - Pipeline 模式，各组件独立可替换
    - 支持文档分块、向量化、向量检索、答案生成
    - 内置内存向量存储，可扩展接入 Qdrant、SQLite

- **多 LLM 支持**
    - OpenAI、DeepSeek、Qwen、Ollama、vLLM
    - 统一 Provider 接口，一行代码切换模型

- **可观测性**
    - 集成 OpenTelemetry，支持 Trace、Metrics 上报

## 快速开始

### 环境要求

- Go 1.21+
- DeepSeek API Key（推荐）或 OpenAI API Key

### 安装依赖

```bash
git clone https://github.com/howerguss/helloagents-go.git
cd helloagents-go
go mod download
```

### 设置环境变量

```bash
# 使用 DeepSeek（推荐，价格低，兼容 OpenAI 格式）
export OPENAI_API_KEY="你的DeepSeek密钥"
export OPENAI_BASE_URL="https://api.deepseek.com/v1"

# 或使用 OpenAI
export OPENAI_API_KEY="你的OpenAI密钥"
```

### 运行示例

```bash
# SimpleAgent 多轮对话
go run examples/simple/main.go

# ReActAgent 工具调用（计算器 + 终端）
go run examples/react/main.go

# 记忆系统演示
go run examples/memory/main.go

# RAG 问答演示
go run examples/rag/main.go

# 天气查询 Agent HTTP 服务（见下方详细说明）
go run examples/weather-agent/main.go
```

---

## Weather Agent —— 落地示例

基于框架实现的天气查询 Agent HTTP 服务，展示了 ReAct 推理循环与 Function Calling 工具调用的完整工程实践。

### 架构

```
POST /api/v1/chat
       │
       ▼
  Gin Handler
  (解析请求 / 并发安全 / context 传递)
       │
       ▼
  ReActAgent
       │
       ├─── 第1轮 LLM 调用 ──► 返回 tool_calls[get_weather]
       │
       ├─── WeatherTool.Execute()
       │         └─► GET https://wttr.in/{city}?format=j1
       │
       └─── 第2轮 LLM 调用 ──► 返回最终回答（finish_reason=stop）
       │
       ▼
  HTTP 响应
  (response + steps + token_usage + duration)
```

### 目录结构

```
examples/weather-agent/
├── main.go                  # 程序入口，组装所有组件
├── tools/
│   └── weather.go           # 天气工具，实现 tools.Tool 接口
└── handler/
    └── handler.go           # Gin HTTP 处理器
```

### 启动服务

```bash
export OPENAI_API_KEY="你的DeepSeek密钥"
export OPENAI_BASE_URL="https://api.deepseek.com/v1"

go run examples/weather-agent/main.go
```

### API 接口

#### POST /api/v1/chat — 多轮对话

保留对话历史，支持连续追问。

```bash
curl -X POST http://localhost:8080/api/v1/chat \
     -H "Content-Type: application/json" \
     -d '{"query": "北京今天天气怎么样？"}'
```

响应：

```json
{
  "response": "北京今天天气不错！☀️\n- 🌡 温度：23°C（体感25°C）\n- 💧 湿度：57%\n- 🌬 风速：4 km/h\n- 👀 能见度：10 km\n\n适合出行，记得防晒～",
  "steps": [
    {
      "type": "thought",
      "content": "好的，我来查一下北京的实时天气！"
    },
    {
      "type": "action",
      "tool_name": "get_weather"
    },
    {
      "type": "observation",
      "tool_name": "get_weather",
      "tool_result": "Beijing，China 实时天气：Sunny，温度 23°C（体感 25°C），湿度 57%，风速 4 km/h，能见度 10 km"
    }
  ],
  "token_usage": {
    "prompt": 841,
    "completion": 194,
    "total": 1035
  },
  "duration": "4.886s"
}
```

#### POST /api/v1/ask — 单轮问答

不保留历史，每次请求独立。

```bash
curl -X POST http://localhost:8080/api/v1/ask \
     -H "Content-Type: application/json" \
     -d '{"query": "上海今天天气怎么样？"}'
```

#### DELETE /api/v1/history — 清空对话历史

```bash
curl -X DELETE http://localhost:8080/api/v1/history
```

响应：`{"message": "对话历史已清空"}`

#### GET /health — 健康检查

```bash
curl http://localhost:8080/health
```

响应：`{"status": "ok", "time": "2026-06-10T09:53:10Z"}`

### 多轮对话示例

```bash
# 第1轮
curl -X POST http://localhost:8080/api/v1/chat \
     -d '{"query": "北京今天天气怎么样？"}'
# → 北京今天晴，23°C...

# 第2轮（Agent 知道在问天气）
curl -X POST http://localhost:8080/api/v1/chat \
     -d '{"query": "那上海呢？"}'
# → 上海今天多云，28°C...

# 清空历史，开始新话题
curl -X DELETE http://localhost:8080/api/v1/history
```

### 技术要点

| 技术点 | 实现方式 |
|--------|---------|
| ReAct 推理循环 | Thought → Action → Observation，循环至 `finish_reason=stop` |
| Function Calling | 工具定义随消息发给 LLM，LLM 返回调用指令，Agent 执行，结果回传 |
| 并发安全 | `sync.Mutex` 保护 Agent 状态，防止并发请求历史混乱 |
| context 传递 | 从 `c.Request.Context()` 透传至 LLM HTTP 请求，客户端断开自动取消 |
| 天气数据源 | [wttr.in](https://wttr.in) 免费天气 API，无需注册 Key |

---

## 模块说明

### pkg/core/llm/

LLM Provider 抽象层，统一不同服务商的接口差异。

```go
// 切换模型只需改这两个参数，上层代码零修改
provider, _ := llm.NewOpenAI(
    llm.WithAPIKey(os.Getenv("OPENAI_API_KEY")),
    llm.WithBaseURL("https://api.deepseek.com/v1"),  // DeepSeek
    llm.WithModel("deepseek-chat"),
)
```

### pkg/agents/

各类 Agent 实现，均基于 `Provider` 接口，互不依赖具体 LLM。

```go
// SimpleAgent：多轮对话
agent, _ := agents.NewSimple(provider,
    agents.WithSystemPrompt("你是一个助手"),
)
output, _ := agent.Run(ctx, agents.Input{Query: "你好"})

// ReActAgent：工具调用
agent, _ := agents.NewReAct(provider, registry,
    agents.WithMaxIterations(5),
)
agent.AddTool(builtin.NewCalculator())
output, _ := agent.Run(ctx, agents.Input{Query: "123 * 456 = ?"})
```

### pkg/tools/

工具系统，实现 `Tool` 接口即可接入任意工具。

```go
type Tool interface {
    Name()        string
    Description() string
    Parameters()  ParameterSchema
    Execute(ctx context.Context, args map[string]interface{}) (string, error)
}
```

### pkg/memory/

三层记忆系统，控制 token 消耗与上下文质量。

```go
mem := memory.NewWorkingMemory(
    memory.WithMaxSize(50),          // 最多保留50条
    memory.WithTokenLimit(3000),     // token 上限
    memory.WithTTL(24*time.Hour),    // 24小时过期
)
```

### pkg/rag/

RAG 检索增强生成管道，Pipeline 模式各组件独立可替换。

```go
pipeline := rag.NewRAGPipeline(
    rag.WithChunker(rag.NewRecursiveCharacterChunker(512, 50)),
    rag.WithEmbedder(provider),
    rag.WithStore(rag.NewInMemoryVectorStore()),
)
pipeline.Ingest(ctx, docs)
resp, _ := pipeline.Query(ctx, "退款政策是什么？", 3)
```

---

## 项目结构

```
helloagents-go/
├── go.mod
├── go.sum
├── README.md
├── Makefile
├── pkg/
│   ├── core/
│   │   ├── llm/          # LLM Provider 接口与多服务商实现
│   │   ├── config/       # 配置管理
│   │   ├── errors/       # 统一错误定义
│   │   └── message/      # 消息类型定义
│   ├── agents/           # Agent 实现（Simple/ReAct/Reflection/PlanSolve）
│   ├── tools/            # 工具系统（接口/注册表/执行器/内置工具）
│   ├── memory/           # 三层记忆系统
│   ├── rag/              # RAG 检索增强生成管道
│   ├── context/          # 上下文工程（GSSC 流水线）
│   ├── protocols/mcp/    # MCP 协议支持
│   ├── image/            # 图像生成
│   ├── evaluation/       # 评估框架（BFCL/GAIA）
│   └── otel/             # OpenTelemetry 可观测性
├── examples/
│   ├── simple/           # SimpleAgent 演示
│   ├── react/            # ReActAgent 工具调用演示
│   ├── memory/           # 记忆系统演示
│   ├── rag/              # RAG 问答演示
│   ├── weather-agent/    # 天气查询 Agent HTTP 服务（落地示例）
│   └── ...
└── tests/
    └── unit/             # 单元测试
```

---

## 环境变量说明

| 变量名 | 说明 | 示例 |
|--------|------|------|
| `OPENAI_API_KEY` | LLM API 密钥 | `sk-xxx`（DeepSeek 或 OpenAI） |
| `OPENAI_BASE_URL` | API 基础地址（非 OpenAI 时必填） | `https://api.deepseek.com/v1` |
| `PORT` | HTTP 服务端口（默认 8080） | `8080` |

> ⚠️ **安全提示**：所有密钥通过环境变量传入，不要硬编码在代码中，不要提交到 git。

---

## 技术栈

- **语言**：Go 1.21+
- **HTTP 框架**：Gin
- **LLM SDK**：go-openai（兼容 OpenAI API 格式的所有服务商）
- **Token 计数**：tiktoken-go
- **可观测性**：OpenTelemetry
- **向量存储**：内存（可扩展 Qdrant/SQLite）

---

[//]: # (## License)

[//]: # ()
[//]: # (MIT)