// Command build checks the files in data/ and generates the static API.
//
//	go run ./cmd/build          # check the data and write dist/api/v1
//	go run ./cmd/build -check   # only check the data
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DEVengerz/Developer-Resources/internal/catalog"
)

func main() {
	dataDir := flag.String("data", "data", "folder with the category JSON files")
	outDir := flag.String("out", "dist", "folder to write the API into")
	checkOnly := flag.Bool("check", false, "only check the data, don't write any files")
	flag.Parse()

	if err := run(*dataDir, *outDir, *checkOnly); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dataDir, outDir string, checkOnly bool) error {
	c, err := catalog.Build(dataDir)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("resources: %d, categories: %d", len(c.Resources), len(c.Categories))

	if checkOnly {
		fmt.Println("data is valid (" + summary + ")")
		return nil
	}
	if err := catalog.Write(c, outDir); err != nil {
		return fmt.Errorf("writing the API: %w", err)
	}
	fmt.Printf("wrote API to %s (%s)\n", filepath.Join(outDir, filepath.FromSlash(catalog.APIPath)), summary)
	return nil
}
