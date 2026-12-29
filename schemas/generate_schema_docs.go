//go:build ignore

// Generate docs/schemas/canonical-records.md from every schema in schemas/canonical/.
// Usage: go run schemas/generate_schema_docs.go -out docs/schemas/canonical-records.md
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type fieldInfo struct {
	Name        string
	Description string
	Required    bool
	Tag         string
}

type schemaInfo struct {
	FileName string
	Title    string
	Fields   []fieldInfo
}

func main() {
	outPath := flag.String("out", "docs/schemas/canonical-records.md", "output file path")
	flag.Parse()

	schemaDir := "schemas/canonical"
	entries, err := os.ReadDir(schemaDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", schemaDir, err)
		os.Exit(1)
	}

	var schemas []schemaInfo
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".schema.json") {
			continue
		}
		info, err := parseSchema(schemaDir, e.Name())
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", e.Name(), err)
			os.Exit(1)
		}
		schemas = append(schemas, *info)
	}

	sort.Slice(schemas, func(i, j int) bool {
		return schemas[i].FileName < schemas[j].FileName
	})

	var buf strings.Builder
	buf.WriteString("# Canonical Records\n\n")
	buf.WriteString("Generated from schemas/canonical/. Each record lists its fields,\n")
	buf.WriteString("whether they are required, and the EN 16931 business-term tag (x-en16931).\n\n")

	for _, s := range schemas {
		buf.WriteString(fmt.Sprintf("## %s\n\n", s.FileName))
		buf.WriteString(fmt.Sprintf("**Title:** %s\n\n", s.Title))
		buf.WriteString("| Field | Required | EN 16931 Tag |\n")
		buf.WriteString("| --- | --- | --- |\n")
		for _, f := range s.Fields {
			req := "no"
			if f.Required {
				req = "yes"
			}
			buf.WriteString(fmt.Sprintf("| %s | %s | %s |\n", f.Name, req, f.Tag))
		}
		buf.WriteString("\n")
	}

	if err := os.WriteFile(*outPath, []byte(buf.String()), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d records)\n", *outPath, len(schemas))
}

func parseSchema(dir, name string) (*schemaInfo, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}

	var schema map[string]interface{}
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}

	title, _ := schema["title"].(string)
	required, _ := schema["required"].([]interface{})
	requiredSet := make(map[string]bool)
	for _, r := range required {
		if s, ok := r.(string); ok {
			requiredSet[s] = true
		}
	}

	props, _ := schema["properties"].(map[string]interface{})

	var fields []fieldInfo
	for name, prop := range props {
		pm, ok := prop.(map[string]interface{})
		if !ok {
			continue
		}
		desc, _ := pm["description"].(string)
		tag, _ := pm["x-en16931"].(string)

		f := fieldInfo{
			Name:        name,
			Description: desc,
			Required:    requiredSet[name],
			Tag:         tag,
		}

		// Handle nested array items (lines)
		if items, ok := pm["items"].(map[string]interface{}); ok {
			if iprops, ok := items["properties"].(map[string]interface{}); ok {
				itemRequired, _ := items["required"].([]interface{})
				itemRequiredSet := make(map[string]bool)
				for _, r := range itemRequired {
					if s, ok := r.(string); ok {
						itemRequiredSet[s] = true
					}
				}
				for iname, iprop := range iprops {
					ipm, ok := iprop.(map[string]interface{})
					if !ok {
						continue
					}
					idesc, _ := ipm["description"].(string)
					itag, _ := ipm["x-en16931"].(string)

					fields = append(fields, fieldInfo{
						Name:        name + "." + iname,
						Description: idesc,
						Required:    itemRequiredSet[iname],
						Tag:         itag,
					})
				}
			}
		}

		fields = append(fields, f)
	}

	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Name < fields[j].Name
	})

	return &schemaInfo{
		FileName: name,
		Title:    title,
		Fields:   fields,
	}, nil
}
