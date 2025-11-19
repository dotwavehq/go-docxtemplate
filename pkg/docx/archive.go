package docx

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
)

type Reader struct {
	files map[string][]byte
}

func Open(path string) (*Reader, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	files := make(map[string][]byte)
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[f.Name] = b
	}
	return &Reader{files: files}, nil
}

func (r *Reader) GetDocumentXML() string {
	if b, ok := r.files["word/document.xml"]; ok {
		return string(b)
	}
	return ""
}

func (r *Reader) Close() error { return nil }

type Writer struct {
	files map[string][]byte
}

func FromReader(r *Reader) (*Writer, error) {
	w := &Writer{files: make(map[string][]byte)}
	for k, v := range r.files {
		w.files[k] = v
	}
	return w, nil
}

func (w *Writer) SetDocumentXML(content string) {
	w.files["word/document.xml"] = []byte(content)
}

func (w *Writer) WriteTo(path string) error {
	buf := new(bytes.Buffer)
	zipW := zip.NewWriter(buf)

	for name, data := range w.files {
		f, err := zipW.Create(name)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		if err != nil {
			return err
		}
	}
	if err := zipW.Close(); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0644)
}
