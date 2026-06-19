package translator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlatten_EmptyObject(t *testing.T) {
	input := map[string]interface{}{}
	result := Flatten(input)
	assert.Equal(t, map[string]interface{}{}, result)
}

func TestFlatten_SingleLevel(t *testing.T) {
	input := map[string]interface{}{"a": "hola"}
	result := Flatten(input)
	assert.Equal(t, map[string]interface{}{"a": "hola"}, result)
}

func TestFlatten_TwoLevels(t *testing.T) {
	input := map[string]interface{}{"a": map[string]interface{}{"b": "texto"}}
	result := Flatten(input)
	assert.Equal(t, map[string]interface{}{"a.b": "texto"}, result)
}

func TestFlatten_ThreeLevels(t *testing.T) {
	input := map[string]interface{}{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"c": map[string]interface{}{
					"d": "profundo",
				},
			},
		},
	}
	result := Flatten(input)
	assert.Equal(t, map[string]interface{}{"a.b.c.d": "profundo"}, result)
}

func TestFlatten_MultipleBranches(t *testing.T) {
	input := map[string]interface{}{
		"login": map[string]interface{}{
			"title":          "Iniciar sesión",
			"username":       "Nombre de usuario",
			"password":       "Contraseña",
			"accept_button":  "Aceptar",
		},
		"errors": map[string]interface{}{
			"invalid_credentials": "Credenciales inválidas",
			"required_fields": map[string]interface{}{
				"username": "El nombre de usuario es obligatorio",
				"password": "La contraseña es obligatoria",
			},
		},
		"footer": map[string]interface{}{
			"contact_us":    "Contáctanos",
			"privacy_policy": "Política de privacidad",
		},
	}

	result := Flatten(input)

	expected := map[string]interface{}{
		"login.title":                     "Iniciar sesión",
		"login.username":                  "Nombre de usuario",
		"login.password":                  "Contraseña",
		"login.accept_button":             "Aceptar",
		"errors.invalid_credentials":      "Credenciales inválidas",
		"errors.required_fields.username": "El nombre de usuario es obligatorio",
		"errors.required_fields.password": "La contraseña es obligatoria",
		"footer.contact_us":               "Contáctanos",
		"footer.privacy_policy":           "Política de privacidad",
	}

	assert.Equal(t, expected, result)
}

func TestFlatten_MixedValues(t *testing.T) {
	input := map[string]interface{}{
		"a": "str",
		"b": map[string]interface{}{
			"c": 42,
			"d": true,
			"e": nil,
		},
	}
	result := Flatten(input)
	assert.Equal(t, "str", result["a"])
	assert.Equal(t, 42, result["b.c"])
	assert.Equal(t, true, result["b.d"])
	assert.Nil(t, result["b.e"])
}

func TestFlatten_ArraysPreserved(t *testing.T) {
	input := map[string]interface{}{
		"a": []interface{}{1, 2, 3},
	}
	result := Flatten(input)
	assert.Equal(t, []interface{}{1, 2, 3}, result["a"])
}

func TestFlatten_NestedWithArray(t *testing.T) {
	input := map[string]interface{}{
		"config": map[string]interface{}{
			"items": []interface{}{"a", "b"},
			"name":  "test",
		},
	}
	result := Flatten(input)
	assert.Equal(t, []interface{}{"a", "b"}, result["config.items"])
	assert.Equal(t, "test", result["config.name"])
}
