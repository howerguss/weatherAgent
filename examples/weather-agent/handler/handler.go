// handler/handler.go
// HTTP 处理器层，用 Gin 把 WeatherAgent 包成 REST API。
//
// 接口设计：
//
//	POST /chat        多轮对话（带历史）
//	POST /ask         单轮问答（不带历史）
//	DELETE /history   清空对话历史
//	GET  /health      健康检查
package handler

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/howerguss/helloagents-go/pkg/agents"
)

// ChatRequest 对话请求体
type ChatRequest struct {
	// Query 用户的问题，必填
	Query string `json:"query" binding:"required"`
}

// ChatResponse 对话响应体
type ChatResponse struct {
	// Response AI 的回答
	Response string `json:"response"`
	// Steps 推理步骤（Thought/Action/Observation 链）
	Steps []StepInfo `json:"steps,omitempty"`
	// TokenUsage token 消耗统计
	TokenUsage TokenUsage `json:"token_usage"`
	// Duration 本次请求耗时
	Duration string `json:"duration"`
}

// StepInfo 推理步骤信息（给前端展示用）
type StepInfo struct {
	Type       string `json:"type"`                  // thought / action / observation
	Content    string `json:"content,omitempty"`     // thought 的内容
	ToolName   string `json:"tool_name,omitempty"`   // action 调用的工具名
	ToolResult string `json:"tool_result,omitempty"` // observation 的结果
}

// TokenUsage token 消耗
type TokenUsage struct {
	Prompt     int `json:"prompt"`
	Completion int `json:"completion"`
	Total      int `json:"total"`
}

// ErrorResponse 错误响应体（统一格式）
type ErrorResponse struct {
	Error string `json:"error"`
}

// AgentHandler 持有 Agent 实例，处理 HTTP 请求
// 注意：一个 AgentHandler 实例对应一个用户会话
// 生产环境需要按 session_id 管理多个 Agent 实例
type AgentHandler struct {
	agent *agents.ReActAgent
	mu    sync.Mutex // 防止并发请求同时修改 agent 状态
}

// NewAgentHandler 创建处理器
func NewAgentHandler(agent *agents.ReActAgent) *AgentHandler {
	return &AgentHandler{agent: agent}
}

// RegisterRoutes 注册所有路由到 gin.Engine
// 调用方式：handler.RegisterRoutes(r)
func (h *AgentHandler) RegisterRoutes(r *gin.Engine) {
	// 健康检查（不需要鉴权，k8s 探针也用这个）
	r.GET("/health", h.Health)

	// Agent 接口组
	api := r.Group("/api/v1")
	{
		api.POST("/chat", h.Chat)       // 多轮对话
		api.POST("/ask", h.Ask)         // 单轮问答
		api.DELETE("/history", h.Clear) // 清空历史
	}
}

// Health 健康检查接口
// GET /health
// 返回服务状态，用于负载均衡和容器编排的存活探测
func (h *AgentHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// Chat 多轮对话接口（保留历史）
// POST /api/v1/chat
// Body: {"query": "北京今天天气怎么样？"}
//
// Agent 会记住之前的对话，可以追问：
//
//	第1轮："北京天气怎么样？"
//	第2轮："那上海呢？"  ← Agent 知道在问天气
func (h *AgentHandler) Chat(c *gin.Context) {
	var req ChatRequest
	// binding:"required" 会自动校验 query 不为空，不满足返回 400
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "query 字段不能为空"})
		return
	}

	// 加锁：同一个 Agent 实例不能并发调用
	// 原因：Agent 内部的 history slice 是有状态的
	h.mu.Lock()
	defer h.mu.Unlock()

	// 调用 Agent（context 从 gin 的 Request 继承，支持客户端断开时自动取消）
	output, err := h.agent.Run(c.Request.Context(), agents.Input{Query: req.Query})
	if err != nil {
		// Agent 内部错误（如超出最大迭代次数、LLM 调用失败）
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.buildResponse(output))
}

// Ask 单轮问答接口（不保留历史）
// POST /api/v1/ask
// 每次请求都是独立的，不受之前对话影响
// 适合无状态的批量查询场景
func (h *AgentHandler) Ask(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "query 字段不能为空"})
		return
	}

	h.mu.Lock()
	// 先清空历史，再执行，执行完再清空
	// 确保本次请求不受之前历史影响，也不污染下一次
	h.agent.ClearHistory()
	output, err := h.agent.Run(c.Request.Context(), agents.Input{Query: req.Query})
	h.agent.ClearHistory()
	h.mu.Unlock()

	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.buildResponse(output))
}

// Clear 清空对话历史
// DELETE /api/v1/history
// 用于开始新话题时重置上下文
func (h *AgentHandler) Clear(c *gin.Context) {
	h.mu.Lock()
	h.agent.ClearHistory()
	h.mu.Unlock()

	c.JSON(http.StatusOK, gin.H{"message": "对话历史已清空"})
}

// buildResponse 把 agents.Output 转换成 HTTP 响应体
// 把框架内部类型和 HTTP 层类型解耦，方便以后修改任一侧
func (h *AgentHandler) buildResponse(output agents.Output) ChatResponse {
	// 转换推理步骤
	steps := make([]StepInfo, 0, len(output.Steps))
	for _, s := range output.Steps {
		step := StepInfo{Type: string(s.Type)}
		switch s.Type {
		case agents.StepTypeThought:
			step.Content = s.Content
		case agents.StepTypeAction:
			step.ToolName = s.ToolName
		case agents.StepTypeObservation:
			step.ToolName = s.ToolName
			step.ToolResult = s.ToolResult
		}
		steps = append(steps, step)
	}

	return ChatResponse{
		Response: output.Response,
		Steps:    steps,
		TokenUsage: TokenUsage{
			Prompt:     output.TokenUsage.PromptTokens,
			Completion: output.TokenUsage.CompletionTokens,
			Total:      output.TokenUsage.TotalTokens,
		},
		Duration: output.Duration.String(),
	}
}
