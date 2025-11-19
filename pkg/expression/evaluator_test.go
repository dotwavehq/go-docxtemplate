package expression

import (
	"testing"
)

func TestEvaluator_GetValue(t *testing.T) {
	eval := New()

	data := map[string]any{
		"Name": "John",
		"User": map[string]any{
			"Address": map[string]any{
				"City": "Berlin",
			},
			"Active": true,
		},
		"Items": []any{
			map[string]any{"Price": 100},
			map[string]any{"Price": 200},
		},
	}

	tests := []struct {
		path      string
		wantValue any
		wantFound bool
	}{
		{"Name", "John", true},
		{"User.Address.City", "Berlin", true},
		{"User.Unknown", nil, false},
		{"Items.0.Price", 100, true},
		{"Items.1.Price", 200, true},
		{"Items.99.Price", nil, false},
	}

	for _, tt := range tests {
		val, found := eval.GetValue(tt.path, data)
		if found != tt.wantFound {
			t.Errorf("GetValue(%q) found = %v, want %v", tt.path, found, tt.wantFound)
		}
		if found && val != tt.wantValue {
			t.Errorf("GetValue(%q) value = %v, want %v", tt.path, val, tt.wantValue)
		}
	}
}

func TestEvaluator_EvaluateCondition(t *testing.T) {
	eval := New()
	data := map[string]any{
		"Price":   101.03,
		"IsAdmin": true,
		"Role":    "Editor",
	}

	tests := []struct {
		cond string
		want bool
	}{
		// Float Comparison
		{"Price == 101.03", true},
		{"Price > 100", true},
		{"Price < 200", true},
		{"Price != 50", true},

		// Boolean
		{"IsAdmin", true},

		// String
		{"Role == 'Editor'", true},
		{"Role == \"Editor\"", true},
		{"Role != 'Admin'", true},

		// False
		{"Price == 101.04", false},
		{"UnknownKey", false},
	}

	for _, tt := range tests {
		if got := eval.EvaluateCondition(tt.cond, data); got != tt.want {
			t.Errorf("EvaluateCondition(%q) = %v, want %v", tt.cond, got, tt.want)
		}
	}
}
