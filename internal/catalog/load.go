package catalog

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// rawCategory mirrors a data file exactly as a contributor wrote it.
type rawCategory struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Resources   []rawResource `json:"resources"`
}

// rawResource mirrors one resource in a data file. Free is a pointer so a
// missing "free" can be told apart from "free": false.
type rawResource struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Level       string   `json:"level"`
	Tags        []string `json:"tags"`
	Free        *bool    `json:"free"`
}

// sourceFile is a data file that parsed as JSON and is ready to be checked.
type sourceFile struct {
	path string
	slug string
	data rawCategory
}

// loadDir parses every .json file in dir. A file that is not valid JSON is
// reported as a Problem so the other files can still be checked. The error
// is only for problems with the folder itself.
func loadDir(dir string) ([]sourceFile, []Problem, error) {
	if _, err := os.Stat(dir); err != nil {
		return nil, nil, fmt.Errorf("reading data folder: %w", err)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, nil, err
	}
	if len(paths) == 0 {
		return nil, nil, fmt.Errorf("no .json files found in %s", dir)
	}

	var files []sourceFile
	var problems []Problem
	for _, path := range paths {
		data, err := parseFile(path)
		if err != nil {
			problems = append(problems, Problem{File: path, Message: err.Error()})
			continue
		}
		files = append(files, sourceFile{
			path: path,
			slug: strings.TrimSuffix(filepath.Base(path), ".json"),
			data: data,
		})
	}
	return files, problems, nil
}

// parseFile strictly decodes one data file. json/v2 already rejects
// duplicate keys, case mismatches and anything after the closing brace;
// RejectUnknownMembers also rejects unknown fields (usually typos).
func parseFile(path string) (rawCategory, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return rawCategory{}, err
	}
	var category rawCategory
	if err := json.Unmarshal(content, &category, json.RejectUnknownMembers(true)); err != nil {
		return rawCategory{}, describeJSONError(content, err)
	}
	return category, nil
}

// describeJSONError turns a json/v2 error into a message with a line number
// and JSON words instead of Go type names.
func describeJSONError(content []byte, err error) error {
	var syntaxErr *jsontext.SyntacticError
	var semanticErr *json.SemanticError

	switch {
	case len(bytes.TrimSpace(content)) == 0:
		return errors.New("the file is empty")

	case errors.As(err, &syntaxErr):
		line := lineAt(content, syntaxErr.ByteOffset)
		switch {
		case errors.Is(err, jsontext.ErrDuplicateName):
			return fmt.Errorf("line %d: %q is written twice", line, syntaxErr.JSONPointer.LastToken())
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("the file ends too early (missing a closing } or ]?)")
		default:
			return fmt.Errorf("line %d: invalid JSON: %v", line, syntaxErr.Err)
		}

	case errors.As(err, &semanticErr):
		line := lineAt(content, semanticErr.ByteOffset)
		field := semanticErr.JSONPointer.LastToken()
		switch {
		case errors.Is(err, json.ErrUnknownName):
			return fmt.Errorf("line %d: unknown field %q (check the spelling)", line, field)
		case field == "":
			return fmt.Errorf("the file should be an object, not %s", kindName(semanticErr.JSONKind))
		default:
			return fmt.Errorf("line %d: %q should be %s, not %s",
				line, field, goTypeName(semanticErr.GoType), kindName(semanticErr.JSONKind))
		}

	default:
		return err
	}
}

// lineAt returns the 1-based line number of a byte offset.
func lineAt(content []byte, offset int64) int {
	offset = min(max(offset, 0), int64(len(content)))
	return bytes.Count(content[:offset], []byte("\n")) + 1
}

// kindName describes a JSON value kind in plain words.
func kindName(k jsontext.Kind) string {
	switch k {
	case 'n':
		return "null"
	case 't', 'f':
		return "true or false"
	case '"':
		return "a string"
	case '0':
		return "a number"
	case '{':
		return "an object"
	case '[':
		return "a list"
	default:
		return "a different kind of value"
	}
}

// goTypeName describes the Go type a field needs, in JSON words.
func goTypeName(t reflect.Type) string {
	if t == nil {
		return "a different kind of value"
	}
	switch t.Kind() {
	case reflect.Pointer:
		return goTypeName(t.Elem())
	case reflect.Bool:
		return "true or false"
	case reflect.String:
		return "a string"
	case reflect.Slice:
		return "a list"
	case reflect.Struct:
		return "an object"
	default:
		return t.String()
	}
}
