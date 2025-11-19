package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/dotwavehq/go-docxtemplate/pkg/docx"
	"github.com/dotwavehq/go-docxtemplate/pkg/template"
)

type TemplateMap map[string]string

func (t *TemplateMap) String() string {
	return fmt.Sprintf("%v", *t)
}

func (t *TemplateMap) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid format: expected alias=path, got %s", value)
	}
	(*t)[parts[0]] = parts[1]
	return nil
}

func main() {
	inputPath := flag.String("in", "", "Input DOCX (Main Template)")
	outputPath := flag.String("out", "", "Output DOCX")
	jsonPath := flag.String("data", "", "JSON Data")

	// Initialisiere die Map
	partials := make(TemplateMap)
	flag.Var(&partials, "t", "Register Partial/Nested Template (e.g. -t Header=header.docx)")

	startDelim := flag.String("del-l", "{{", "Start Delimiter")
	endDelim := flag.String("del-r", "}}", "End Delimiter")

	flag.Parse()

	if *inputPath == "" || *outputPath == "" || *jsonPath == "" {
		fmt.Println("Usage: go-docxtemplate -in main.docx -out res.docx -data d.json -t Header=head.docx -t Footer=foot.docx")
		os.Exit(1)
	}

	data, err := loadJSON(*jsonPath)
	if err != nil {
		log.Fatal(err)
	}

	docReader, err := docx.Open(*inputPath)
	if err != nil {
		log.Fatal(err)
	}
	defer docReader.Close()

	docWriter, err := docx.FromReader(docReader)
	if err != nil {
		log.Fatal(err)
	}

	config := template.Config{StartDelim: *startDelim, EndDelim: *endDelim}
	engine := template.NewEngine(config, docWriter)

	for alias, path := range partials {
		engine.RegisterPartial(alias, path)
	}

	processedXML, err := engine.Execute(docReader.GetDocumentXML(), data)
	if err != nil {
		log.Fatalf("Processing failed: %v", err)
	}

	docWriter.SetDocumentXML(processedXML)
	if err := docWriter.WriteTo(*outputPath); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Done.")
}

func loadJSON(path string) (map[string]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var data map[string]any
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}
