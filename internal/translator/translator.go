package translator

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/translation-service/internal/ai"
)

// Request represents a translation request payload.
type Request struct {
	InputData       map[string]interface{} `json:"input_data"`
	InputLanguage   string                 `json:"input_language"`
	TargetLanguages []string               `json:"target_languages"`
}

// ResponseItem represents a single translated language output.
type ResponseItem struct {
	Language   string                 `json:"language"`
	OutputData map[string]interface{} `json:"output_data"`
}

// Response represents the standard API response.
type Response struct {
	Success   bool           `json:"success"`
	ErrorCode *string        `json:"errorCode"`
	Message   string         `json:"message"`
	Data      []ResponseItem `json:"data"`
}

// systemPrompt is the constant system prompt used for all translations.
const systemPrompt = `Eres un traductor experto en internacionalización de interfaces. Tu tarea es traducir los valores de un objeto JSON plano, manteniendo las claves exactamente iguales. No debes modificar, eliminar ni agregar claves. Solo traduce los valores que sean texto (string).

IMPORTANTE: Devuelve ÚNICAMENTE el JSON válido sin ningún texto adicional, sin markdown, ni explicaciones.`

// Service orchestrates the translation pipeline.
type Service struct {
	provider ai.Provider
}

// NewService creates a new translation service with the given AI provider.
func NewService(provider ai.Provider) *Service {
	return &Service{provider: provider}
}

// Translate processes a translation request through the full pipeline.
func (s *Service) Translate(ctx context.Context, req *Request) *Response {
	// 1. Validate payload
	if req.InputData == nil {
		return errorResponse("Invalid input: input_data is required")
	}
	if req.InputLanguage == "" {
		return errorResponse("Invalid input: input_language is required")
	}
	if len(req.TargetLanguages) == 0 {
		return errorResponse("Invalid input: target_languages must be a non-empty array")
	}

	// 2. Flatten input data
	flatData := Flatten(req.InputData)
	flatJSON, err := json.Marshal(flatData)
	if err != nil {
		return errorResponse(fmt.Sprintf("Internal error: failed to flatten input: %v", err))
	}

	// 3. Translate for each target language in parallel
	type langResult struct {
		language string
		flat     map[string]interface{}
		err      error
	}

	results := make(chan langResult, len(req.TargetLanguages))
	var wg sync.WaitGroup

	for _, lang := range req.TargetLanguages {
		wg.Add(1)
		go func(targetLang string) {
			defer wg.Done()

			userPrompt := fmt.Sprintf("Idioma de origen: %s\nIdioma de destino: %s\n\nAquí tienes el objeto plano a traducir:\n%s",
				req.InputLanguage, targetLang, string(flatJSON))

			rawResponse, err := s.provider.Translate(ctx, systemPrompt, userPrompt)
			if err != nil {
				results <- langResult{language: targetLang, err: fmt.Errorf("AI provider error for language %s: %w", targetLang, err)}
				return
			}

			translatedFlat, err := ParseLLMResponse(rawResponse)
			if err != nil {
				results <- langResult{language: targetLang, err: fmt.Errorf("Invalid JSON response for language %s: %w", targetLang, err)}
				return
			}

			results <- langResult{language: targetLang, flat: translatedFlat}
		}(lang)
	}

	// Wait for all translations to complete
	wg.Wait()
	close(results)

	// 4. Collect results and check for errors
	type translatedItem struct {
		language string
		nested   map[string]interface{}
	}

	var items []translatedItem
	for r := range results {
		if r.err != nil {
			return errorResponse(r.err.Error())
		}
		items = append(items, translatedItem{language: r.language, nested: r.flat})
	}

	// 5. Unflatten and build response
	data := make([]ResponseItem, 0, len(items))
	for _, item := range items {
		nested := Unflatten(item.nested)
		data = append(data, ResponseItem{
			Language:   item.language,
			OutputData: nested,
		})
	}

	return &Response{
		Success:   true,
		ErrorCode: nil,
		Message:   "Success",
		Data:      data,
	}
}

// errorResponse creates a standard error response.
func errorResponse(message string) *Response {
	return &Response{
		Success:   false,
		ErrorCode: nil,
		Message:   message,
		Data:      nil,
	}
}
