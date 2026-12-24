package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	log "github.com/nesdivad/mp3_parser/pkg/mp3log"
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

	log.LogInfo.Printf("Exporting library to the following path: %s", targetPath)

	scriptLines := []string{
		`set posixPath to system attribute "EXPORT_PATH"`,
		`tell application "Music" to activate`,
		`delay 1`,
		`tell application "System Events"`,
		`    tell process "Music"`,
		`        -- Åpne Arkiv -> Bibliotek -> Eksporter bibliotek...`,
		`        click menu item "Eksporter bibliotek…" of menu 1 of menu item "Bibliotek" of menu 1 of menu bar item "Arkiv" of menu bar 1`,
		`        delay 1.5`,
		`        -- Åpne "Gå til mappe"-dialogen i lagringsvinduet`,
		`        keystroke "g" using {command down, shift down}`,
		`        delay 1`,
		`        -- Skriv inn stien og trykk Enter`,
		`        set value of text field 1 of sheet 1 of window 1 to posixPath`,
		`        delay 0.5`,
		`        keystroke return`,
		`        delay 1`,
		`        -- Trykk på Lagre`,
		`        keystroke return`,
		`    end tell`,
		`end tell`,
	}
	// Vi bygger argumentene dynamically ved å legge til "-e" foran hver eneste linje
	args := []string{}
	for _, line := range scriptLines {
		args = append(args, "-e", line)
	}
	cmd := exec.Command("osascript", args...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("EXPORT_PATH=%s", targetPath))

	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error while exporting: %v\n", err)
	}

	log.LogInfo.Println("Library export successful!")
}
