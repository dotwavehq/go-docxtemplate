package template

import (
	"regexp"
	"strings"
)

func (e *Engine) processRemovals(content string, data map[string]any) string {
	content = e.processStructureRemoval(content, data, `(?s)<w:tr(?: [^>]*)?>.*?</w:tr>`)
	content = e.processStructureRemoval(content, data, `(?s)<w:p(?: [^>]*)?>.*?</w:p>`)

	return content
}

func (e *Engine) processStructureRemoval(content string, data map[string]any, containerRegexStr string) string {
	containerRegex := regexp.MustCompile(containerRegexStr)

	matches := containerRegex.FindAllStringIndex(content, -1)
	if len(matches) == 0 {
		return content
	}

	for i := len(matches) - 1; i >= 0; i-- {
		start, end := matches[i][0], matches[i][1]
		blockXML := content[start:end]

		tagMatch := e.patterns.RemoveIf.FindStringSubmatch(blockXML)

		if len(tagMatch) < 2 {
			continue
		}

		fullTag := tagMatch[0]
		condition := tagMatch[1]

		shouldRemove := e.evaluator.EvaluateCondition(condition, data)

		if shouldRemove {
			content = content[:start] + content[end:]
		} else {
			cleanedBlock := strings.Replace(blockXML, fullTag, "", 1)
			content = content[:start] + cleanedBlock + content[end:]
		}
	}

	return content
}
