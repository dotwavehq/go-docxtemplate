package template

import (
	"fmt"
	"regexp"
	"strings"
)

func (e *Engine) processTableLoops(content string, data map[string]any) string {
	rowRegex := regexp.MustCompile(`(?s)<w:tr(?: [^>]*)?>.*?</w:tr>`)
	allRows := rowRegex.FindAllStringIndex(content, -1)
	if len(allRows) == 0 {
		return content
	}

	for i := len(allRows) - 1; i >= 0; i-- {
		start, end := allRows[i][0], allRows[i][1]
		rowXML := content[start:end]

		match := e.patterns.TableLoop.FindStringSubmatch(rowXML)
		if len(match) < 2 {
			continue
		}
		arrayKey := match[1]

		items, ok := e.evaluator.GetValue(arrayKey, data)
		if !ok {
			content = content[:start] + content[end:]
			continue
		}

		list, ok := toSliceOfMaps(items)
		if !ok || len(list) == 0 {
			content = content[:start] + content[end:]
			continue
		}

		var builder strings.Builder

		loopStartParams := fmt.Sprintf(`%sforeach\s+%s%s`, e.patterns.StartDelim, regexp.QuoteMeta(arrayKey), e.patterns.EndDelim)
		loopStartRe := regexp.MustCompile(loopStartParams)

		for _, item := range list {
			ctx := merge(data, item)
			row := rowXML

			row = loopStartRe.ReplaceAllString(row, "")
			row = e.patterns.ForeachEnd.ReplaceAllString(row, "")

			row = e.processConditionals(row, ctx)
			row = e.processValues(row, ctx)
			builder.WriteString(row)
		}
		content = content[:start] + builder.String() + content[end:]
	}
	return content
}

func (e *Engine) processLoops(content string, data map[string]any) string {
	validKeyPattern := `([\w\.\-]+)`

	pat := fmt.Sprintf(`(?s)%sforeach\s+%s%s(.*?)%sendforeach%s`,
		e.patterns.StartDelim, validKeyPattern, e.patterns.EndDelim,
		e.patterns.StartDelim, e.patterns.EndDelim)

	re := regexp.MustCompile(pat)

	for {
		loc := re.FindStringSubmatchIndex(content)
		if loc == nil {
			break
		}

		fullStart, fullEnd := loc[0], loc[1]
		keyStart, keyEnd := loc[2], loc[3]
		bodyStart, bodyEnd := loc[4], loc[5]

		key := content[keyStart:keyEnd]
		body := content[bodyStart:bodyEnd]

		items, ok := e.evaluator.GetValue(key, data)
		if !ok {
			content = content[:fullStart] + content[fullEnd:]
			continue
		}
		list, ok := toSliceOfMaps(items)
		if !ok {
			content = content[:fullStart] + content[fullEnd:]
			continue
		}

		var builder strings.Builder
		for _, item := range list {
			ctx := merge(data, item)
			processed := e.processLoops(body, ctx)
			processed = e.processConditionals(processed, ctx)
			processed = e.processValues(processed, ctx)
			builder.WriteString(processed)
		}
		content = content[:fullStart] + builder.String() + content[fullEnd:]
	}
	return content
}

func toSliceOfMaps(v any) ([]map[string]any, bool) {
	if s, ok := v.([]any); ok {
		result := make([]map[string]any, 0, len(s))
		for _, item := range s {
			if m, ok := item.(map[string]any); ok {
				result = append(result, m)
			}
		}
		return result, true
	}
	if s, ok := v.([]map[string]any); ok {
		return s, true
	}
	return nil, false
}

func merge(base, overlay map[string]any) map[string]any {
	res := make(map[string]any, len(base)+len(overlay))
	for k, v := range base {
		res[k] = v
	}
	for k, v := range overlay {
		res[k] = v
	}
	return res
}
