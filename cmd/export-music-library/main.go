package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	if runtime.GOOS != "darwin" {
		fmt.Println("unsupported OS")
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Println("No output path supplied. Usage: ./export-itunes <path>")
		os.Exit(1)
	}

	path := os.Args[1]
	if path == "" {
		fmt.Println("No output path supplied")
		os.Exit(1)
	}

	targetPath, err := filepath.Abs(path)
	if err != nil {
		fmt.Println("unable to create absolute path from supplied path")
		os.Exit(1)
	}

	log.Printf("Exporting library to the following path: %s", targetPath)

	script := `
			set posixPath to system attribute "EXPORT_PATH"
			set macPath to (POSIX file posixPath) as text

			tell application "Music"
					try
							with timeout of 300 seconds
									export library to file macPath format XML
							end timeout
					on error errMsg
							log errMsg
							error errMsg
					end try
			end tell
	`

	cmd := exec.Command("osascript", "-e", script)
	cmd.Env = append(os.Environ(), fmt.Sprintf("EXPORT_PATH=%s", targetPath))

	cmd.Stderr = os.Stdout
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error while exporting: %v\n", err)
	}

	log.Println("Library export successful!")
}
