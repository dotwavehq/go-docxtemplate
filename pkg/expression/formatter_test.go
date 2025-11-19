package expression

import "testing"

func TestToString_Formatting(t *testing.T) {
	tests := []struct {
		val    any
		format string
		want   string
	}{
		// Standard
		{123.456, "", "123.456"},
		{"Text", "", "Text"},
		{123.456, "%.2f", "123.46"},

		// Custom Patterns
		{1234.5, "#.##0,00", "1.234,50"},
		{1234.5, "#,##0.00", "1,234.50"},
		{1234.5, "$ #,##0.00", "$ 1,234.50"},
		{75.5, "0.0 %", "75.5 %"},
	}

	for _, tt := range tests {
		got := ToString(tt.val, tt.format)
		if got != tt.want {
			t.Errorf("ToString(%v, %q) = %q, want %q", tt.val, tt.format, got, tt.want)
		}
	}
}
