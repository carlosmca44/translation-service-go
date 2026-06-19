package translator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// markdownCodeBlockRegex matches ```json ... ``` or ``` ... ``` blocks.
var markdownCodeBlockRegex = regexp.MustCompile("```json\\s*|\\s*```")

// ParseLLMResponse cleans and parses the LLM response text into a flat map.
// It handles:
// - Trimming whitespace
// - Removing markdown code block markers (```json and ```)
// - JSON parsing
func ParseLLMResponse(rawText string) (map[string]interface{}, error) {
	cleaned := strings.TrimSpace(rawText)
	cleaned = markdownCodeBlockRegex.ReplaceAllString(cleaned, "")

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w. Raw text: %s", err, cleaned)
	}
	return result, nil
}
