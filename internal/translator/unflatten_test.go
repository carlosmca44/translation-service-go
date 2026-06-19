package translator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnflatten_EmptyObject(t *testing.T) {
	input := map[string]interface{}{}
	result := Unflatten(input)
	assert.Equal(t, map[string]interface{}{}, result)
}

func TestUnflatten_SimpleKeys(t *testing.T) {
	input := map[string]interface{}{"a": "valor"}
	result := Unflatten(input)
	assert.Equal(t, map[string]interface{}{"a": "valor"}, result)
}

func TestUnflatten_DotNotation(t *testing.T) {
	input := map[string]interface{}{"a.b": "valor"}
	result := Unflatten(input)
	assert.Equal(t, map[string]interface{}{"a": map[string]interface{}{"b": "valor"}}, result)
}

func TestUnflatten_MultipleLevels(t *testing.T) {
	input := map[string]interface{}{
		"a.b.c": "profundo",
		"x.y":   "otro",
	}
	result := Unflatten(input)
	expected := map[string]interface{}{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"c": "profundo",
			},
		},
		"x": map[string]interface{}{
			"y": "otro",
		},
	}
	assert.Equal(t, expected, result)
}

func TestUnflatten_IgnoreTargetLanguage(t *testing.T) {
	input := map[string]interface{}{
		"target_language": "en",
		"a":               "x",
	}
	result := Unflatten(input)
	assert.Equal(t, map[string]interface{}{"a": "x"}, result)
	assert.NotContains(t, result, "target_language")
}

func TestUnflatten_FullStructure(t *testing.T) {
	input := map[string]interface{}{
		"login.title":                 "Log in",
		"login.username":              "Username",
		"login.password":              "Password",
		"login.accept_button":         "Accept",
		"errors.invalid_credentials":  "Invalid credentials",
		"errors.required_fields.username": "Username is required",
		"errors.required_fields.password": "Password is required",
		"footer.contact_us":           "Contact us",
		"footer.privacy_policy":       "Privacy policy",
	}

	result := Unflatten(input)

	expected := map[string]interface{}{
		"login": map[string]interface{}{
			"title":          "Log in",
			"username":       "Username",
			"password":       "Password",
			"accept_button":  "Accept",
		},
		"errors": map[string]interface{}{
			"invalid_credentials": "Invalid credentials",
			"required_fields": map[string]interface{}{
				"username": "Username is required",
				"password": "Password is required",
			},
		},
		"footer": map[string]interface{}{
			"contact_us":    "Contact us",
			"privacy_policy": "Privacy policy",
		},
	}

	assert.Equal(t, expected, result)
}

func TestUnflatten_NonStringValues(t *testing.T) {
	input := map[string]interface{}{
		"a":   42,
		"b.c": true,
		"d.e": nil,
	}
	result := Unflatten(input)
	assert.Equal(t, 42, result["a"])
	assert.Equal(t, true, result["b"].(map[string]interface{})["c"])
	assert.Nil(t, result["d"].(map[string]interface{})["e"])
}
