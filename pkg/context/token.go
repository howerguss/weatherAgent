package context

import (
"strings"

tiktoken "github.com/pkoukk/tiktoken-go"

"github.com/howerguss/helloagents-go/pkg/core/message"
)

// TokenCounter 定义 Token 计数接口。
type TokenCounter interface {
Count(text string) int
CountMessages(messages []message.Message) int
}

// TiktokenCounter 使用 tiktoken 实现精确的 Token 计数。
type TiktokenCounter struct {
encoding *tiktoken.Tiktoken
model    string
}

type TiktokenOption func(*TiktokenCounter)

func WithModel(model string) TiktokenOption {
return func(c *TiktokenCounter) {
c.model = model
}
}

func NewTiktokenCounter(opts ...TiktokenOption) (*TiktokenCounter, error) {
c := &TiktokenCounter{model: "gpt-4o"}
for _, opt := range opts {
opt(c)
}
encoding, err := tiktoken.EncodingForModel(c.model)
if err != nil {
encoding, err = tiktoken.GetEncoding("cl100k_base")
if err != nil {
return nil, err
}
}
c.encoding = encoding
return c, nil
}

func (c *TiktokenCounter) Count(text string) int {
if c.encoding == nil {
return estimateTokens(text)
}
return len(c.encoding.Encode(text, nil, nil))
}

func (c *TiktokenCounter) CountMessages(messages []message.Message) int {
tokensPerMessage := 3
tokensPerName := 1
total := 0
for _, msg := range messages {
total += tokensPerMessage
total += c.Count(string(msg.Role))
total += c.Count(msg.Content)
if msg.Name != "" {
total += c.Count(msg.Name) + tokensPerName
}
}
total += 3
return total
}

// EstimatedCounter 使用字符估算实现 Token 计数（tiktoken 不可用时的降级方案）。
type EstimatedCounter struct {
CharsPerToken float64
}

func NewEstimatedCounter() *EstimatedCounter {
return &EstimatedCounter{CharsPerToken: 4.0}
}

func (c *EstimatedCounter) Count(text string) int {
if c.CharsPerToken <= 0 {
c.CharsPerToken = 4.0
}
return int(float64(len(text)) / c.CharsPerToken)
}

func (c *EstimatedCounter) CountMessages(messages []message.Message) int {
tokensPerMessage := 4
total := 0
for _, msg := range messages {
total += tokensPerMessage
total += c.Count(string(msg.Role))
total += c.Count(msg.Content)
if msg.Name != "" {
total += c.Count(msg.Name) + 1
}
}
total += 3
return total
}

func estimateTokens(text string) int {
charCount := len(text)
wordCount := len(strings.Fields(text))
if wordCount == 0 {
return charCount / 4
}
charBasedTokens := charCount / 4
wordBasedTokens := int(float64(wordCount) * 1.3)
return (charBasedTokens + wordBasedTokens) / 2
}

func DefaultTokenCounter() TokenCounter {
counter, err := NewTiktokenCounter()
if err != nil {
return NewEstimatedCounter()
}
return counter
}

var _ TokenCounter = (*TiktokenCounter)(nil)
var _ TokenCounter = (*EstimatedCounter)(nil)
