package translator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseLLMResponse_CleanJSON(t *testing.T) {
	input := `{"a":"b"}`
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"a": "b"}, result)
}

func TestParseLLMResponse_WithJSONMarkdown(t *testing.T) {
	input := "```json\n{\"a\":\"b\"}\n```"
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"a": "b"}, result)
}

func TestParseLLMResponse_WithPlainMarkdown(t *testing.T) {
	input := "```\n{\"a\":\"b\"}\n```"
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"a": "b"}, result)
}

func TestParseLLMResponse_WhitespaceOnly(t *testing.T) {
	input := "   "
	_, err := ParseLLMResponse(input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid JSON")
}

func TestParseLLMResponse_InvalidJSON(t *testing.T) {
	input := `{"a":`
	_, err := ParseLLMResponse(input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid JSON")
}

func TestParseLLMResponse_NoJSON(t *testing.T) {
	input := "Hola mundo"
	_, err := ParseLLMResponse(input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid JSON")
}

func TestParseLLMResponse_WithExtraWhitespace(t *testing.T) {
	input := "  {\"key\":\"value\"}  "
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"key": "value"}, result)
}

func TestParseLLMResponse_ComplexObject(t *testing.T) {
	input := `{"login.title":"Log in","login.username":"Username"}`
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, "Log in", result["login.title"])
	assert.Equal(t, "Username", result["login.username"])
}

func TestParseLLMResponse_MultilineJSON(t *testing.T) {
	input := `{
		"a": "b",
		"c": "d"
	}`
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, "b", result["a"])
	assert.Equal(t, "d", result["c"])
}

func TestParseLLMResponse_EmptyObject(t *testing.T) {
	input := `{}`
	result, err := ParseLLMResponse(input)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{}, result)
}
