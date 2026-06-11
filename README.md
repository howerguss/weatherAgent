# HelloAgents-go

> 轻量级、模块化的 Go 语言 AI Agent 框架，基于 [jjyaoao/HelloAgents](https://github.com/jjyaoao/HelloAgents) 使用 Go 语言重新实现。

## 项目简介

本项目实现了一套完整的 AI Agent 框架，涵盖从 LLM 接入、Agent 推理、工具调用到记忆管理、RAG 检索的能力。在HelloAgents框架基础上，实现了一个**天气查询 Agent HTTP 服务**作为落地示例。

## 框架架构

| 层级     | 模块                                                        | 说明                                                         |
| -------- | ----------------------------------------------------------- | ------------------------------------------------------------ |
| 应用层   | `examples/simple` `examples/react` `examples/weather-agent` | 各场景演示与落地服务                                         |
| Agent 层 | `pkg/agents`                                                | SimpleAgent / ReActAgent / ReflectionAgent / PlanAndSolveAgent |
| 工具层   | `pkg/tools`                                                 | Tool 接口 / Registry / Executor / 内置工具                   |
| 记忆层   | `pkg/memory`                                                | WorkingMemory / EpisodicMemory / SemanticMemory              |
| 检索层   | `pkg/rag`                                                   | 文档加载 / 分块 / 向量化 / 检索 / 生成                       |
| 核心层   | `pkg/core/llm`                                              | Provider 接口 / OpenAI / DeepSeek / Qwen / Ollama            |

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

# 天气查询 Agent HTTP 服务
go run examples/weather-agent/main.go
```

---

## Weather Agent —— 落地示例

基于框架实现的天气查询 Agent HTTP 服务，展示了 ReAct 推理循环与 Function Calling 工具调用的完整工程实践。

### 请求处理流程

```
用户请求
  │
  ▼
Gin Handler（解析 JSON / 并发安全 / context 传递）
  │
  ▼
ReActAgent.Run()
  │
  ├─ [第1轮] LLM 调用 → 返回 tool_calls: get_weather(city="北京")
  │
  ├─ WeatherTool.Execute() → GET https://wttr.in/北京?format=j1
  │                        → 返回 "Beijing: Sunny, 23°C, 湿度57%"
  │
  └─ [第2轮] LLM 调用 → 读到天气数据 → 返回最终回答（finish_reason=stop）
  │
  ▼
HTTP 响应（response + steps + token_usage + duration）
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

响应示例：

```json
{
  "response": "北京今天天气不错！☀️\n- 🌡 温度：23°C（体感25°C）\n- 💧 湿度：57%\n- 🌬 风速：4 km/h\n- 👀 能见度：10 km",
  "steps": [
    {"type": "thought", "content": "好的，我来查一下北京的实时天气！"},
    {"type": "action", "tool_name": "get_weather"},
    {"type": "observation", "tool_name": "get_weather", "tool_result": "Beijing: Sunny, 23°C, 湿度57%..."}
  ],
  "token_usage": {"prompt": 841, "completion": 194, "total": 1035},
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
# 响应：{"message": "对话历史已清空"}
```

#### GET /health — 健康检查

```bash
curl http://localhost:8080/health
# 响应：{"status": "ok", "time": "2026-06-10T09:53:10Z"}
```

### 多轮对话示例

```bash
# 第1轮
curl -X POST http://localhost:8080/api/v1/chat \
     -H "Content-Type: application/json" \
     -d '{"query": "北京今天天气怎么样？"}'
# → 北京今天晴，23°C...

# 第2轮（Agent 知道还在问天气）
curl -X POST http://localhost:8080/api/v1/chat \
     -H "Content-Type: application/json" \
     -d '{"query": "那上海呢？"}'
# → 上海今天多云，28°C...

# 开始新话题前清空历史
curl -X DELETE http://localhost:8080/api/v1/history
```

### 技术要点

| 技术点           | 实现方式                                                     |
| ---------------- | ------------------------------------------------------------ |
| ReAct 推理循环   | Thought → Action → Observation，循环至 `finish_reason=stop`  |
| Function Calling | 工具定义随消息发给 LLM，LLM 返回调用指令，Agent 执行后结果回传 |
| 并发安全         | `sync.Mutex` 保护 Agent 状态，防止并发请求历史混乱           |
| context 传递     | 从 `c.Request.Context()` 透传至 LLM HTTP 请求，客户端断开自动取消 |
| 天气数据源       | [wttr.in](https://wttr.in) 免费天气 API，无需注册 Key        |

---

## 模块说明

### pkg/core/llm/ — LLM Provider

统一不同服务商的接口差异，切换模型只需改两个参数。

```go
provider, _ := llm.NewOpenAI(
    llm.WithAPIKey(os.Getenv("OPENAI_API_KEY")),
    llm.WithBaseURL("https://api.deepseek.com/v1"),
    llm.WithModel("deepseek-chat"),
)
```

### pkg/agents/ — Agent 实现

```go
// SimpleAgent：多轮对话
agent, _ := agents.NewSimple(provider,
    agents.WithSystemPrompt("你是一个助手"),
)

// ReActAgent：工具调用
agent, _ := agents.NewReAct(provider, registry,
    agents.WithMaxIterations(5),
)
agent.AddTool(builtin.NewCalculator())
```

### pkg/tools/ — 工具系统

实现 `Tool` 接口即可接入任意工具：

```go
type Tool interface {
    Name()        string
    Description() string
    Parameters()  ParameterSchema
    Execute(ctx context.Context, args map[string]interface{}) (string, error)
}
```

### pkg/memory/ — 记忆系统

```go
mem := memory.NewWorkingMemory(
    memory.WithMaxSize(50),
    memory.WithTokenLimit(3000),
    memory.WithTTL(24*time.Hour),
)
```

### pkg/rag/ — RAG 管道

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
├── go.mod / go.sum
├── README.md
├── Makefile
├── pkg/
│   ├── core/
│   │   ├── llm/          # Provider 接口与多服务商实现
│   │   ├── config/       # 配置管理
│   │   ├── errors/       # 统一错误定义
│   │   └── message/      # 消息类型定义
│   ├── agents/           # Agent 实现
│   ├── tools/            # 工具系统
│   ├── memory/           # 三层记忆系统
│   ├── rag/              # RAG 检索增强生成
│   ├── context/          # 上下文工程
│   ├── protocols/mcp/    # MCP 协议支持
│   └── otel/             # OpenTelemetry 可观测性
├── examples/
│   ├── simple/           # SimpleAgent 演示
│   ├── react/            # ReActAgent 演示
│   ├── memory/           # 记忆系统演示
│   ├── rag/              # RAG 问答演示
│   └── weather-agent/    # 天气查询 Agent HTTP 服务
└── tests/unit/           # 单元测试
```

---

## 环境变量

| 变量名            | 说明                             | 示例                          |
| ----------------- | -------------------------------- | ----------------------------- |
| `OPENAI_API_KEY`  | LLM API 密钥                     | `sk-xxx`                      |
| `OPENAI_BASE_URL` | API 基础地址（非 OpenAI 时必填） | `https://api.deepseek.com/v1` |
| `PORT`            | HTTP 服务端口，默认 8080         | `8080`                        |

> ⚠️ 所有密钥通过环境变量传入，不要硬编码在代码中，不要提交到 git。

## 技术栈

- **语言**：Go 1.21+
- **HTTP 框架**：Gin
- **LLM SDK**：go-openai
- **Token 计数**：tiktoken-go
- **可观测性**：OpenTelemetry

## License
