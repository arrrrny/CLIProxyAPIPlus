package helps

import (
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/usage"
	"github.com/tidwall/gjson"
	"github.com/tiktoken-go/tokenizer"
)

// Fork compatibility shims: the fork's executor code calls these names while
// upstream's helps package has moved to its v8 equivalents.

// CountClaudeChatTokens counts Claude chat tokens; the tokenizer argument is
// kept for the fork's legacy call sites and the shared input-token counter does
// the work.
func CountClaudeChatTokens(enc tokenizer.Codec, payload []byte) (int64, error) {
	return CountClaudeInputTokens(payload)
}

// CollectOpenAIContent appends every textual content segment of an OpenAI
// message tree to segments.
func CollectOpenAIContent(content gjson.Result, segments *[]string) {
	if !content.Exists() {
		return
	}
	if content.IsArray() {
		for _, item := range content.Array() {
			CollectOpenAIContent(item, segments)
		}
		return
	}
	if content.IsObject() {
		for _, key := range []string{"text", "content", "input_text", "output_text"} {
			if v := content.Get(key); v.Exists() {
				CollectOpenAIContent(v, segments)
			}
		}
		return
	}
	if s := content.String(); s != "" {
		*segments = append(*segments, s)
	}
}

// ParseGeminiCLIUsage parses a non-streaming Gemini CLI usage payload.
func ParseGeminiCLIUsage(data []byte) usage.Detail {
	return ParseGeminiUsage(data)
}

// ParseGeminiCLIStreamUsage parses one streaming Gemini CLI usage line.
func ParseGeminiCLIStreamUsage(line []byte) (usage.Detail, bool) {
	return ParseGeminiStreamUsage(line)
}
