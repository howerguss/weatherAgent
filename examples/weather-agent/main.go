package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/howerguss/helloagents-go/pkg/agents"
	"github.com/howerguss/helloagents-go/pkg/core/llm"
	"github.com/howerguss/helloagents-go/pkg/tools"

	weatherhandler "github.com/howerguss/helloagents-go/examples/weather-agent/handler"
	weathertools "github.com/howerguss/helloagents-go/examples/weather-agent/tools"
)

func main() {
	llmKey := os.Getenv("OPENAI_API_KEY")
	if llmKey == "" {
		log.Fatal("请设置环境变量 OPENAI_API_KEY（填写你的 DeepSeek 密钥）")
	}

	llmBaseURL := os.Getenv("OPENAI_BASE_URL")
	if llmBaseURL == "" {
		llmBaseURL = "https://api.deepseek.com/v1"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	provider, err := llm.NewOpenAI(
		llm.WithAPIKey(llmKey),
		llm.WithBaseURL(llmBaseURL),
		llm.WithModel("deepseek-chat"),
	)
	if err != nil {
		log.Fatalf("创建 LLM Provider 失败: %v", err)
	}
	defer provider.Close()

	registry := tools.NewRegistry()
	registry.MustRegister(weathertools.NewWeatherTool())

	systemPrompt := `你是一个天气查询助手。
你可以使用 get_weather 工具查询任何城市的实时天气。
用中文回答，回答要简洁友好。
如果用户没有指定城市，请询问用户想查哪个城市。
查到天气后，可以适当给出穿衣或出行建议。`

	agent, err := agents.NewReAct(
		provider,
		registry,
		agents.WithName("WeatherAgent"),
		agents.WithSystemPrompt(systemPrompt),
		agents.WithMaxIterations(3),
	)
	if err != nil {
		log.Fatalf("创建 ReActAgent 失败: %v", err)
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	h := weatherhandler.NewAgentHandler(agent)
	h.RegisterRoutes(r)

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("🌤  Weather Agent 启动成功\n")
	fmt.Printf("📡  监听地址：http://localhost%s\n\n", addr)
	fmt.Printf("测试命令：\n")
	fmt.Printf("  curl -X POST http://localhost%s/api/v1/chat -H \"Content-Type: application/json\" -d '{\"query\": \"北京今天天气怎么样？\"}'\n\n", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
