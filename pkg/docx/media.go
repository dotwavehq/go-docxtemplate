package docx

import (
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type ContentTypes struct {
	XMLName   xml.Name   `xml:"Types"`
	Xmlns     string     `xml:"xmlns,attr"`
	Defaults  []Default  `xml:"Default"`
	Overrides []Override `xml:"Override"`
}

type Default struct {
	Extension   string `xml:"Extension,attr"`
	ContentType string `xml:"ContentType,attr"`
}

type Override struct {
	PartName    string `xml:"PartName,attr"`
	ContentType string `xml:"ContentType,attr"`
}

type Relationships struct {
	XMLName       xml.Name       `xml:"Relationships"`
	Namespace     string         `xml:"xmlns,attr"`
	Relationships []Relationship `xml:"Relationship"`
}

type Relationship struct {
	Id     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

func (w *Writer) EnsureContentType(extension string, contentType string) error {
	extension = strings.TrimPrefix(extension, ".")

	ctXML, ok := w.files["[Content_Types].xml"]
	if !ok {
		return fmt.Errorf("[Content_Types].xml missing")
	}

	var types ContentTypes
	if err := xml.Unmarshal(ctXML, &types); err != nil {
		return err
	}

	for _, d := range types.Defaults {
		if strings.EqualFold(d.Extension, extension) {
			return nil
		}
	}

	types.Defaults = append(types.Defaults, Default{
		Extension:   extension,
		ContentType: contentType,
	})

	output, err := xml.Marshal(types)
	if err != nil {
		return err
	}
	w.files["[Content_Types].xml"] = []byte(xml.Header + string(output))
	return nil
}

func (w *Writer) AddImage(base64String string) (string, error) {
	parts := strings.Split(base64String, ",")
	rawData := base64String
	ext := ".png"

	if len(parts) > 1 {
		rawData = parts[1]
		if strings.Contains(parts[0], "jpeg") || strings.Contains(parts[0], "jpg") {
			ext = ".jpeg"
		}
	}

	data, err := base64.StdEncoding.DecodeString(rawData)
	if err != nil {
		return "", fmt.Errorf("invalid base64: %w", err)
	}

	return w.EmbedImage(data, ext)
}

func (w *Writer) EmbedImage(data []byte, extension string) (string, error) {
	extension = strings.ToLower(extension)
	if !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}

	mime := "image/png"
	if extension == ".jpeg" || extension == ".jpg" {
		mime = "image/jpeg"
	}

	if err := w.EnsureContentType(extension, mime); err != nil {
		return "", err
	}

	relsXML, ok := w.files["word/_rels/document.xml.rels"]
	if !ok {
		return "", fmt.Errorf("document.xml.rels not found")
	}

	var rels Relationships
	if err := xml.Unmarshal(relsXML, &rels); err != nil {
		return "", err
	}

	maxId := 0
	for _, r := range rels.Relationships {
		if strings.HasPrefix(r.Id, "rId") {
			idNum, _ := strconv.Atoi(r.Id[3:])
			if idNum > maxId {
				maxId = idNum
			}
		}
	}
	newId := fmt.Sprintf("rId%d", maxId+1)

	imgFileName := fmt.Sprintf("image%d%s", maxId+1, extension)
	w.files["word/media/"+imgFileName] = data

	newRel := Relationship{
		Id:     newId,
		Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
		Target: "media/" + imgFileName,
	}
	rels.Relationships = append(rels.Relationships, newRel)

	output, err := xml.Marshal(rels)
	if err != nil {
		return "", err
	}
	w.files["word/_rels/document.xml.rels"] = []byte(xml.Header + string(output))

	return newId, nil
}
