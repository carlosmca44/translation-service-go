package translator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAIProvider implements ai.Provider for testing.
type mockAIProvider struct {
	name         string
	model        string
	translateFn  func(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

func (m *mockAIProvider) Translate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	return m.translateFn(ctx, systemPrompt, userPrompt)
}

func (m *mockAIProvider) Name() string {
	if m.name == "" {
		return "mock"
	}
	return m.name
}

func (m *mockAIProvider) Model() string {
	if m.model == "" {
		return "mock-model"
	}
	return m.model
}

func TestTranslator_SingleLanguage(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"key":"translated"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "original"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.True(t, resp.Success)
	assert.Len(t, resp.Data, 1)
	assert.Equal(t, "es", resp.Data[0].Language)
}

func TestTranslator_MultipleLanguages(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"key":"translated"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "hello"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es", "fr", "de"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.True(t, resp.Success)
	assert.Len(t, resp.Data, 3)
	assert.Equal(t, "es", resp.Data[0].Language)
	assert.Equal(t, "fr", resp.Data[1].Language)
	assert.Equal(t, "de", resp.Data[2].Language)
}

func TestTranslator_ProviderError(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return "", assert.AnError
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "value"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Message, "AI provider error")
	assert.Nil(t, resp.Data)
}

func TestTranslator_EmptyInputData(t *testing.T) {
	mock := &mockAIProvider{}
	svc := NewService(mock)

	req := &Request{
		InputData:       nil,
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Equal(t, "Invalid input: input_data is required", resp.Message)
}

func TestTranslator_EmptyInputLanguage(t *testing.T) {
	mock := &mockAIProvider{}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"a": "b"},
		InputLanguage:   "",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Equal(t, "Invalid input: input_language is required", resp.Message)
}

func TestTranslator_EmptyTargetLanguages(t *testing.T) {
	mock := &mockAIProvider{}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"a": "b"},
		InputLanguage:   "en",
		TargetLanguages: []string{},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Equal(t, "Invalid input: target_languages must be a non-empty array", resp.Message)
}

func TestTranslator_NestedStructurePreserved(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"login.title":"Log in","login.username":"Username","errors.invalid_credentials":"Invalid credentials"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData: map[string]interface{}{
			"login": map[string]interface{}{
				"title":    "Iniciar sesión",
				"username": "Nombre de usuario",
			},
			"errors": map[string]interface{}{
				"invalid_credentials": "Credenciales inválidas",
			},
		},
		InputLanguage:   "es",
		TargetLanguages: []string{"en"},
	}

	resp := svc.Translate(context.Background(), req)
	require.True(t, resp.Success)
	require.Len(t, resp.Data, 1)

	output := resp.Data[0].OutputData
	login, ok := output["login"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "Log in", login["title"])
	assert.Equal(t, "Username", login["username"])

	errors, ok := output["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "Invalid credentials", errors["invalid_credentials"])
}

func TestTranslator_InvalidJSONResponse(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `not json`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "value"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Message, "Invalid JSON response")
}

func TestTranslator_ConcurrentRequests(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"key":"translated"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "value"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es", "fr", "de", "it", "pt"},
	}

	resp := svc.Translate(context.Background(), req)
	require.True(t, resp.Success)
	assert.Len(t, resp.Data, 5)
}

func TestTranslator_SuccessResponseFormat(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"key":"translated"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData:       map[string]interface{}{"key": "hello"},
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.True(t, resp.Success)
	assert.Nil(t, resp.ErrorCode)
	assert.Equal(t, "Success", resp.Message)
	assert.NotNil(t, resp.Data)
}

func TestTranslator_ErrorResponseFormat(t *testing.T) {
	mock := &mockAIProvider{}
	svc := NewService(mock)

	req := &Request{
		InputData:       nil,
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	resp := svc.Translate(context.Background(), req)
	assert.False(t, resp.Success)
	assert.Nil(t, resp.ErrorCode)
	assert.NotEmpty(t, resp.Message)
	assert.Nil(t, resp.Data)
}

func TestTranslator_DeterministicStructure(t *testing.T) {
	mock := &mockAIProvider{
		translateFn: func(ctx context.Context, s, u string) (string, error) {
			return `{"key":"translated"}`, nil
		},
	}
	svc := NewService(mock)

	req := &Request{
		InputData: map[string]interface{}{
			"nested": map[string]interface{}{
				"deep": map[string]interface{}{
					"value": "test",
				},
			},
		},
		InputLanguage:   "en",
		TargetLanguages: []string{"es"},
	}

	for i := 0; i < 3; i++ {
		resp := svc.Translate(context.Background(), req)
		require.True(t, resp.Success)
		require.Len(t, resp.Data, 1)
		output := resp.Data[0].OutputData
		nested, ok := output["nested"].(map[string]interface{})
		require.True(t, ok)
		deep, ok := nested["deep"].(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, "translated", deep["value"])
	}
}
