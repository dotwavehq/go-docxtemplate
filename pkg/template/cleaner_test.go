package template

import (
	"testing"
)

func TestCleaner_Clean(t *testing.T) {
	config := DefaultConfig()
	patterns := buildPatterns(config)
	cleaner := &Cleaner{patterns: patterns}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple clean tag",
			input:    `<w:p><w:r><w:t>{{Name}}</w:t></w:r></w:p>`,
			expected: `<w:p><w:r><w:t>{{Name}}</w:t></w:r></w:p>`,
		},
		{
			name:     "Broken tag split in two",
			input:    `<w:p><w:r><w:t>{</w:t><w:t>{Name}}</w:t></w:r></w:p>`,
			expected: `<w:p><w:r><w:t>{{Name}}</w:t><w:t></w:t></w:r></w:p>`,
		},
		{
			name:     "Broken tag split deeply",
			input:    `<w:p><w:t>Vorname: {{</w:t><w:t>User</w:t><w:t>.</w:t><w:t>Name}}</w:t></w:p>`,
			expected: `<w:p><w:t>Vorname: {{User.Name}}</w:t><w:t></w:t><w:t></w:t><w:t></w:t></w:p>`,
		},
		{
			name:     "Multiple tags in paragraph",
			input:    `<w:p><w:t>{</w:t><w:t>{A}}</w:t><w:t> - </w:t><w:t>{</w:t><w:t>{B}}</w:t></w:p>`,
			expected: `<w:p><w:t>{{A}}</w:t><w:t></w:t><w:t> - </w:t><w:t>{{B}}</w:t><w:t></w:t></w:p>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleaner.Clean(tt.input)
			if got != tt.expected {
				t.Errorf("Cleaner.Clean() = %v, want %v", got, tt.expected)
			}
		})
	}
}
