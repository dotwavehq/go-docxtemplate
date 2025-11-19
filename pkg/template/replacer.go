package template

import (
	"regexp"
	"strings"

	"github.com/dotwavehq/go-docxtemplate/pkg/expression"
)

func (e *Engine) processValues(content string, data map[string]any) string {
	wtRegex := regexp.MustCompile(`(<w:t[^>]*>)(.*?)(</w:t>)`)

	return wtRegex.ReplaceAllStringFunc(content, func(wtMatch string) string {
		subMatch := wtRegex.FindStringSubmatch(wtMatch)
		if len(subMatch) < 3 {
			return wtMatch
		}

		tagOpen := subMatch[1]
		text := subMatch[2]
		tagClose := subMatch[3]

		text = e.patterns.Placeholder.ReplaceAllStringFunc(text, func(placeholder string) string {
			matches := e.patterns.Placeholder.FindStringSubmatch(placeholder)

			if len(matches) < 2 {
				return placeholder
			}

			key := matches[1]
			format := ""

			if len(matches) > 2 {
				format = strings.TrimSpace(matches[2])
			}

			val, ok := e.evaluator.GetValue(key, data)
			if !ok {
				return placeholder
			}

			return expression.ToString(val, format)
		})

		return tagOpen + text + tagClose
	})
}
