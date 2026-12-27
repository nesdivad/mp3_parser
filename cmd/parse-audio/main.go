package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/nesdivad/mp3_parser/pkg/domain"
	"github.com/nesdivad/mp3_parser/pkg/m4a"
	"github.com/nesdivad/mp3_parser/pkg/mp3"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

var (
	pathFlag           string
	outputFlag         string
	supportedFileTypes map[string]func(path string) (domain.Track, error) = map[string]func(path string) (domain.Track, error){
		".m4a": m4a.ParseFile,
		".mp3": mp3.ParseFile,
	}

	errMissingExtension         = errors.New("file extension is missing")
	errUnsupportedFileExtension = errors.New("file extension is not supported")
)

func init() {
	flag.StringVar(&pathFlag, "path", "", fmt.Sprintf("Path to the file. Supported file extensions: %v", slices.Collect(maps.Keys(supportedFileTypes))))
	flag.StringVar(&outputFlag, "output", "", "Store the output in a file. Defaults to stdout")
}

func validateFlags() {
	if pathFlag == "" {
		flag.Usage()
		os.Exit(1)
	}
}

func writeResult(result any) error {
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	if outputFlag == "" {
		_, err = fmt.Fprintln(os.Stdout, string(b))
		return err
	}

	if err := os.WriteFile(outputFlag, b, 0644); err != nil {
		return err
	}
	mp3log.LogInfo.Printf("Wrote to: %s", outputFlag)
	return nil
}

func main() {
	flag.Parse()
	validateFlags()

	ext := filepath.Ext(pathFlag)
	if ext == "" {
		mp3log.LogError.Fatal(errMissingExtension)
	}

	parseFn, found := supportedFileTypes[ext]
	if !found {
		mp3log.LogError.Fatal(errUnsupportedFileExtension)
	}

	track, err := parseFn(pathFlag)
	if err != nil {
		mp3log.LogError.Fatal(err)
	}

	if err := writeResult(track); err != nil {
		mp3log.LogError.Fatal(err)
	}

}
