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

	files, err := readZipFiles(r.File)
	if err != nil {
		return nil, err
	}

	return &Reader{files: files}, nil
}

func OpenFromReader(r io.Reader) (*Reader, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	zipReader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, err
	}

	files, err := readZipFiles(zipReader.File)
	if err != nil {
		return nil, err
	}

	return &Reader{files: files}, nil
}

func readZipFiles(files []*zip.File) (map[string][]byte, error) {
	fileMap := make(map[string][]byte)
	for _, f := range files {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		fileMap[f.Name] = b
	}
	return fileMap, nil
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
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return w.Write(f)
}

func (w *Writer) Write(writer io.Writer) error {
	zipW := zip.NewWriter(writer)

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
	return zipW.Close()
}
