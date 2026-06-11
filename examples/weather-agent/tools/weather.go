package tools

import (
"context"
"encoding/json"
"fmt"
"io"
"net/http"
"net/url"
"time"

"github.com/howerguss/helloagents-go/pkg/tools"
)

// WeatherTool 天气查询工具，使用 wttr.in 免费 API（无需 Key）
type WeatherTool struct {
httpClient *http.Client
}

func NewWeatherTool() *WeatherTool {
return &WeatherTool{
httpClient: &http.Client{Timeout: 10 * time.Second},
}
}

func (t *WeatherTool) Name() string { return "get_weather" }

func (t *WeatherTool) Description() string {
return "获取指定城市的实时天气，包括温度、天气状况、湿度、风速等。输入城市名（中文或英文均可）。"
}

func (t *WeatherTool) Parameters() tools.ParameterSchema {
return tools.ParameterSchema{
Type: "object",
Properties: map[string]tools.PropertySchema{
"city": {
Type:        "string",
Description: "城市名称，如：北京、上海、New York",
},
},
Required: []string{"city"},
}
}

// wttr.in 响应结构（只取我们需要的字段）
type wttrResponse struct {
CurrentCondition []struct {
TempC       string `json:"temp_C"`
FeelsLikeC  string `json:"FeelsLikeC"`
Humidity    string `json:"humidity"`
Visibility  string `json:"visibility"`
WindspeedKmph string `json:"windspeedKmph"`
WeatherDesc []struct {
Value string `json:"value"`
} `json:"weatherDesc"`
} `json:"current_condition"`
NearestArea []struct {
AreaName []struct{ Value string `json:"value"` } `json:"areaName"`
Country  []struct{ Value string `json:"value"` } `json:"country"`
} `json:"nearest_area"`
}

func (t *WeatherTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
// 取城市参数
cityRaw, ok := args["city"]
if !ok {
return "", fmt.Errorf("缺少参数 city")
}
city, ok := cityRaw.(string)
if !ok || city == "" {
return "", fmt.Errorf("city 必须是非空字符串")
}

// 构建请求：format=j1 返回 JSON
apiURL := fmt.Sprintf("https://wttr.in/%s?format=j1", url.PathEscape(city))
req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
if err != nil {
return "", err
}
// wttr.in 需要设置 User-Agent，否则返回 HTML
req.Header.Set("User-Agent", "curl/7.58.0")

resp, err := t.httpClient.Do(req)
if err != nil {
return "", fmt.Errorf("请求天气 API 失败: %w", err)
}
defer resp.Body.Close()

body, err := io.ReadAll(resp.Body)
if err != nil {
return "", err
}

var result wttrResponse
if err := json.Unmarshal(body, &result); err != nil {
return "", fmt.Errorf("解析天气数据失败: %w", err)
}
if len(result.CurrentCondition) == 0 {
return "", fmt.Errorf("未找到城市 %s 的天气数据", city)
}

cur := result.CurrentCondition[0]
desc := "未知"
if len(cur.WeatherDesc) > 0 {
desc = cur.WeatherDesc[0].Value
}

// 解析城市名
cityName := city
if len(result.NearestArea) > 0 {
area := result.NearestArea[0]
if len(area.AreaName) > 0 {
cityName = area.AreaName[0].Value
if len(area.Country) > 0 {
cityName += "，" + area.Country[0].Value
}
}
}

return fmt.Sprintf(
"%s 实时天气：%s，温度 %s°C（体感 %s°C），湿度 %s%%，风速 %s km/h，能见度 %s km",
cityName, desc, cur.TempC, cur.FeelsLikeC,
cur.Humidity, cur.WindspeedKmph, cur.Visibility,
), nil
}

var _ tools.Tool = (*WeatherTool)(nil)
