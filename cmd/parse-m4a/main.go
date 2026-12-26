package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/nesdivad/mp3_parser/pkg/m4a"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

var pathFlag string
var outputFlag string

func init() {
	flag.StringVar(&pathFlag, "path", "", "The root directory for which to start scanning for mp3-files")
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

	track, err := m4a.ParseFile(pathFlag)
	if err != nil {
		mp3log.LogError.Fatal(err)
	}

	if err := writeResult(track); err != nil {
		mp3log.LogError.Fatal(err)
	}
}
