package template

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
)

type relationships struct {
	Relationships []relationship `xml:"Relationship"`
}
type relationship struct {
	Id     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

func (e *Engine) processImports(content string) (string, error) {
	var lastErr error

	content = e.patterns.Import.ReplaceAllStringFunc(content, func(match string) string {
		submatches := e.patterns.Import.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return ""
		}

		identifier := strings.TrimSpace(submatches[1])

		var cacheKey string
		var sourceIsBytes bool
		var filePath string

		if _, hasBytes := e.partialBytes[identifier]; hasBytes {
			sourceIsBytes = true
			cacheKey = "byte:" + identifier
		} else if registeredPath, hasPath := e.partials[identifier]; hasPath {
			filePath = registeredPath
			cacheKey = registeredPath
		} else {
			filePath = identifier
			cacheKey = identifier
		}

		if cached, hit := e.partialCache[cacheKey]; hit {
			return cached
		}

		var importedXML string
		var err error

		if sourceIsBytes {
			importedXML, err = e.importPartialFromBytes(e.partialBytes[identifier])
		} else {
			importedXML, err = e.importPartialFromFile(filePath)
		}

		if err != nil {
			lastErr = fmt.Errorf("import failed '%s': %w", identifier, err)
			return fmt.Sprintf("<!-- Import Error: %v -->", err)
		}

		importedXML = e.cleaner.Clean(importedXML)

		finalXML := fmt.Sprintf("</w:t></w:r></w:p>%s<w:p><w:r><w:t>", importedXML)

		e.partialCache[cacheKey] = finalXML
		return finalXML
	})

	return content, lastErr
}

func (e *Engine) importPartialFromFile(path string) (string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer r.Close()

	return e.extractAndMergePartial(&r.Reader)
}

func (e *Engine) importPartialFromBytes(data []byte) (string, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	return e.extractAndMergePartial(r)
}

func (e *Engine) extractAndMergePartial(r *zip.Reader) (string, error) {
	docFile := findFile(r, "word/document.xml")
	if docFile == nil {
		return "", fmt.Errorf("invalid docx structure")
	}
	xmlBytes, err := readFile(docFile)
	if err != nil {
		return "", err
	}
	xmlContent := string(xmlBytes)

	relsFile := findFile(r, "word/_rels/document.xml.rels")
	idMapping := make(map[string]string)

	if relsFile != nil {
		relsBytes, _ := readFile(relsFile)
		var rels relationships
		if err := xml.Unmarshal(relsBytes, &rels); err == nil {
			for _, rel := range rels.Relationships {
				if strings.Contains(rel.Type, "/image") {
					targetPath := "word/" + rel.Target
					if strings.HasPrefix(rel.Target, "media/") {
						targetPath = "word/media/" + filepath.Base(rel.Target)
					}

					imgFile := findFile(r, targetPath)
					if imgFile != nil {
						imgData, _ := readFile(imgFile)
						ext := filepath.Ext(targetPath)

						newId, err := e.docWriter.EmbedImage(imgData, ext)
						if err == nil {
							idMapping[rel.Id] = newId
						}
					}
				}
			}
		}
	}

	body := extractBody(xmlContent)

	for oldId, newId := range idMapping {
		body = strings.ReplaceAll(body, fmt.Sprintf(`"%s"`, oldId), fmt.Sprintf(`"%s"`, newId))
	}

	body = regexp.MustCompile(`<w:sectPr[^>]*>.*?</w:sectPr>`).ReplaceAllString(body, "")

	return body, nil
}

func findFile(r *zip.Reader, name string) *zip.File {
	for _, f := range r.File {
		if strings.EqualFold(filepath.ToSlash(f.Name), filepath.ToSlash(name)) {
			return f
		}
	}
	return nil
}

func readFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func extractBody(content string) string {
	start := strings.Index(content, "<w:body")
	if start == -1 {
		return ""
	}

	startContent := strings.Index(content[start:], ">") + start + 1

	end := strings.LastIndex(content, "</w:body>")
	if end == -1 || end < startContent {
		return ""
	}

	return content[startContent:end]
}
