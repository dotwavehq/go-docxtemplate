package template

import (
	"strings"
	"testing"
)

func TestEngine_Execute_RemoveIf(t *testing.T) {
	engine := NewEngine(DefaultConfig(), nil)

	data := map[string]any{
		"Price": 0,
	}

	rawXML := `
		<w:tbl>
			<w:tr>
				<w:tc><w:t>Header</w:t></w:tc>
			</w:tr>
			<w:tr>
				<w:tc><w:t>Item A</w:t></w:tc>
			</w:tr>
			<w:tr>
				<w:t>{{remove_if Price == 0}}</w:t>
				<w:tc><w:t>Free Item</w:t></w:tc>
			</w:tr>
		</w:tbl>
	`

	result, err := engine.Execute(rawXML, data)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if strings.Contains(result, "Free Item") {
		t.Error("Expected 'Free Item' row to be removed, but found it in result")
	}
	if strings.Contains(result, "Item A") == false {
		t.Error("Expected 'Item A' to remain, but it is gone")
	}
}
