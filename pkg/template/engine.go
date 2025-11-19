package template

import (
	"fmt"
	"regexp"

	"github.com/dotwavehq/go-docxtemplate/pkg/docx"
	"github.com/dotwavehq/go-docxtemplate/pkg/expression"
)

// TagPatterns holds all compiled regexes to avoid recompiling them constantly
type TagPatterns struct {
	StartDelim string
	EndDelim   string

	AnyTag      *regexp.Regexp
	Placeholder *regexp.Regexp

	ForeachStart *regexp.Regexp
	ForeachEnd   *regexp.Regexp
	TableLoop    *regexp.Regexp

	Image    *regexp.Regexp
	RemoveIf *regexp.Regexp
	Import   *regexp.Regexp

	IfStart *regexp.Regexp
	Else    *regexp.Regexp
	EndIf   *regexp.Regexp

	Cleanup *regexp.Regexp
}

type Engine struct {
	evaluator *expression.Evaluator
	cleaner   *Cleaner
	patterns  *TagPatterns
	docWriter *docx.Writer

	partials     map[string]string
	partialBytes map[string][]byte
	partialCache map[string]string
}

func NewEngine(config Config, writer *docx.Writer) *Engine {
	return &Engine{
		evaluator:    expression.New(),
		cleaner:      &Cleaner{patterns: buildPatterns(config)},
		patterns:     buildPatterns(config),
		docWriter:    writer,
		partials:     make(map[string]string),
		partialBytes: make(map[string][]byte),
		partialCache: make(map[string]string),
	}
}

func (e *Engine) RegisterPartial(alias, path string) {
	e.partials[alias] = path
}

func (e *Engine) RegisterPartialBytes(alias string, data []byte) {
	e.partialBytes[alias] = data
}

func buildPatterns(c Config) *TagPatterns {
	s := regexp.QuoteMeta(c.StartDelim)
	e := regexp.QuoteMeta(c.EndDelim)

	validKey := `[\w\.\-]+`

	return &TagPatterns{
		StartDelim: s,
		EndDelim:   e,

		AnyTag:      regexp.MustCompile(fmt.Sprintf(`(?s)%s.*?%s`, s, e)),
		Placeholder: regexp.MustCompile(fmt.Sprintf(`(?s)%s(%s)(?:\s*:\s*(.*?))?%s`, s, validKey, e)),

		ForeachStart: regexp.MustCompile(fmt.Sprintf(`(?s)%sforeach\s+%s%s`, s, validKey, e)),
		ForeachEnd:   regexp.MustCompile(fmt.Sprintf(`(?s)%sendforeach%s`, s, e)),
		TableLoop:    regexp.MustCompile(fmt.Sprintf(`(?s)%sforeach\s+(%s)%s`, s, validKey, e)),

		IfStart: regexp.MustCompile(fmt.Sprintf(`(?s)%sif\s+(.*?)%s`, s, e)),
		Else:    regexp.MustCompile(fmt.Sprintf(`(?s)%selse%s`, s, e)),
		EndIf:   regexp.MustCompile(fmt.Sprintf(`(?s)%sendif%s`, s, e)),

		RemoveIf: regexp.MustCompile(fmt.Sprintf(`(?s)%sremove_if\s+(.*?)%s`, s, e)),
		Import:   regexp.MustCompile(fmt.Sprintf(`(?s)%simport\s+(.*?)%s`, s, e)),
		Image:    regexp.MustCompile(fmt.Sprintf(`(?s)%simage\s+(%s)(?:\s*:\s*(.*?))?%s`, s, validKey, e)),
		Cleanup:  regexp.MustCompile(fmt.Sprintf(`%sif\s+.*?%s|%selse%s|%sendif%s|%sforeach\s+.*?%s|%s\s*endforeach\s*%s`, s, e, s, e, s, e, s, e, s, e)),
	}
}

func (e *Engine) Execute(rawXML string, data map[string]any) (string, error) {
	content := rawXML

	content = e.cleaner.Clean(content)

	var err error
	content, err = e.processImports(content)
	if err != nil {
		return "", err
	}

	content = e.cleaner.Clean(content)

	content = e.processTableLoops(content, data)
	content = e.processLoops(content, data)

	content, err = e.processImages(content, data)
	if err != nil {
		return "", err
	}

	content = e.processRemovals(content, data)
	content = e.processConditionals(content, data)
	content = e.processValues(content, data)

	content = e.patterns.Cleanup.ReplaceAllString(content, "")

	return content, nil
}
