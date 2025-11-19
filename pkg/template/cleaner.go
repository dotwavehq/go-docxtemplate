package template

import (
	"regexp"
	"strings"
)

type Cleaner struct {
	patterns *TagPatterns
}

func (c *Cleaner) Clean(content string) string {
	pRegex := regexp.MustCompile(`(?s)(<w:p(?: [^>]*)?>)(.*?)(</w:p>)`)
	return pRegex.ReplaceAllStringFunc(content, func(match string) string {
		return c.fixFragment(match)
	})
}

func (c *Cleaner) fixFragment(fragment string) string {
	wtRegex := regexp.MustCompile(`(<w:t[^>]*>)(.*?)(</w:t>)`)
	matches := wtRegex.FindAllStringSubmatchIndex(fragment, -1)
	if len(matches) == 0 {
		return fragment
	}

	var plainTextBuilder strings.Builder
	plainTextToSegIdx := []int{}

	type segment struct {
		text         string
		original     string
		contentStart int
		contentEnd   int
	}
	segments := make([]segment, 0, len(matches))

	for i, m := range matches {
		text := fragment[m[4]:m[5]]
		segments = append(segments, segment{
			text:         text,
			original:     text,
			contentStart: m[4],
			contentEnd:   m[5],
		})
		plainTextBuilder.WriteString(text)
		for k := 0; k < len(text); k++ {
			plainTextToSegIdx = append(plainTextToSegIdx, i)
		}
	}

	plainText := plainTextBuilder.String()

	tagMatches := c.patterns.AnyTag.FindAllStringIndex(plainText, -1)

	if len(tagMatches) == 0 {
		return fragment
	}

	charOwnership := make([]int, len(plainText))
	for i := range charOwnership {
		charOwnership[i] = plainTextToSegIdx[i]
	}

	hasChanges := false
	for _, tm := range tagMatches {
		start, end := tm[0], tm[1]
		anchorSeg := plainTextToSegIdx[start]
		isSplit := false
		for k := start; k < end; k++ {
			if plainTextToSegIdx[k] != anchorSeg {
				isSplit = true
				break
			}
		}
		if isSplit {
			hasChanges = true
			for k := start; k < end; k++ {
				charOwnership[k] = anchorSeg
			}
		}
	}

	if !hasChanges {
		return fragment
	}

	newContents := make([]strings.Builder, len(segments))
	for i, char := range plainText {
		target := charOwnership[i]
		newContents[target].WriteRune(char)
	}

	result := fragment
	for i := len(segments) - 1; i >= 0; i-- {
		newTxt := newContents[i].String()
		if segments[i].original != newTxt {
			s := segments[i]
			result = result[:s.contentStart] + newTxt + result[s.contentEnd:]
		}
	}
	return result
}
