package template

import (
	"fmt"
	"regexp"
	"strings"
)

func (e *Engine) processConditionals(content string, data map[string]any) string {
	pat := fmt.Sprintf(`(?s)%sif\s+(.*?)%s(.*?)(?:%selse%s(.*?))?%sendif%s`,
		e.patterns.StartDelim, e.patterns.EndDelim,
		e.patterns.StartDelim, e.patterns.EndDelim,
		e.patterns.StartDelim, e.patterns.EndDelim)

	re := regexp.MustCompile(pat)

	for {
		match := re.FindStringSubmatch(content)
		if len(match) == 0 {
			break
		}

		fullMatch := match[0]
		condition := match[1]
		ifBlock := match[2]
		elseBlock := ""
		if len(match) > 3 {
			elseBlock = match[3]
		}

		result := e.evaluator.EvaluateCondition(condition, data)
		replacement := ""
		if result {
			replacement = ifBlock
		} else {
			replacement = elseBlock
		}

		content = strings.Replace(content, fullMatch, replacement, 1)
	}
	return content
}
