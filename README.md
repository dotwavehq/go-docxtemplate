# go-docxtemplate Template Engine

[![Go Reference](https://pkg.go.dev/badge/github.com/yourusername/godocx.svg)](https://pkg.go.dev/github.com/yourusername/godocx)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](LICENSE)

**go-docxtemplate** is a logic-aware DOCX template engine for Go. It generates Microsoft Word documents by merging JSON data with `.docx` templates.

go-docxtemplate preserves word styles, supports complex loops (tables & lists), nested templates (partials), conditional styling, and dynamic image injection.

## 🚀 Features

- **📝 Formatting:** Format numbers, currencies, and dates directly in Word (e.g., `{{Price : #,##0.00 €}}`).
- **🔄 Logic & Loops:** Full support for `{{if}}`, `{{else}}`, and `{{foreach}}` loops (tables and text).
- **🖼️ Images:** Inject Base64 images dynamically with resizing (`{{image Logo : 200 100}}`).
- **🧩 Nested Templates:** Import other DOCX files (e.g., Headers/Footers) into the main document.
- **✂️ Conditional Removal:** Remove entire table rows or paragraphs based on data (`{{remove_if IsEmpty}}`).

## 📦 Installation

### CLI Tool
```bash
go install github.com/dotwavehq/go-docxtemplate/cmd/cli@latest
```

### As a Library

```bash
go get install github.com/dotwavehq/go-docxtemplate
```

## 🛠 Usage

### CLI Example

Generate a document by merging a template with JSON data and including a partial header.

```bash
go-docxtemplate \
  -in template.docx \
  -out invoice.docx \
  -data payload.json \
  -t Header=./templates/header.docx \
  -del-l "{{" -del-r "}}"
```

### Library Example

```go
package main

import (
    "github.com/dotwavehq/go-docxtemplate/pkg/docx"
    "github.com/dotwavehq/go-docxtemplate/pkg/template"
)

func main() {
    // 1. Open Template
    reader, _ := docx.Open("template.docx")
    defer reader.Close()
    
    // 2. Prepare Writer & Engine
    writer, _ := docx.FromReader(reader)
    engine := template.NewEngine(template.DefaultConfig(), writer)
    
    // 3. Register Partials (Optional)
    engine.RegisterPartial("Header", "templates/header.docx")

    // 4. Execute with Data
    data := map[string]any{
        "Customer": map[string]any{"Name": "ACME Corp"},
    }
    xmlContent, _ := engine.Execute(reader.GetDocumentXML(), data)

    // 5. Save
    writer.SetDocumentXML(xmlContent)
    writer.WriteTo("output.docx")
}
```

## 📝 Template Syntax Guide

### 1. Basic Placeholders & Formatting

Values can be formatted using standard patterns (like Excel or Java).

```
Syntax	JSON Data	Result
{{Name}}	"John"	John
{{Price : #.##0,00}}	1250.5	1.250,50
{{Price : $ #,##0.00}}	1250.5	$ 1,250.50
{{Percent : 0 %}}	85	85 %
```

### 2. Conditionals (If/Else)

Control visibility of text.

```
{{if User.IsAdmin}}
    ACCESS GRANTED
{{else}}
    ACCESS DENIED
{{endif}}
```

### 3. Loops (Foreach)

Can be used in running text or inside Table Rows. If placed inside a table row, the row is duplicated for each item.

```
{{foreach Items}}
   - {{Name}}: {{Price}}
{{endforeach}}
```

### 4. Conditional Removal (remove_if)

Removes the entire paragraph or table row if the condition is true.

```
{{remove_if Price == 0}}
```

### 5. Images

Inject Base64 encoded images from your JSON.

```
Auto size: {{image Signature}}
Fixed size: {{image Logo : 300 100}} (Width Height in px)
```

### 6. Nested Templates (Imports)

Inject other DOCX files. Great for components like Headers or Terms & Conditions.

```
{{import Header}}
(Requires registering the alias Header via CLI -t Header=file.docx or engine.RegisterPartial()).
```

## ⚖️ License

This project is licensed under the AGPL v3 License.
