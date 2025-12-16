package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Check if folder path is provided
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <folder-path>")
		return
	}

	targetDir := os.Args[1]

	// Load rules
	rulesFile, err := os.ReadFile("rules.json")
	if err != nil {
		fmt.Println("Error reading rules.json:", err)
		return
	}

	var rules map[string][]string
	err = json.Unmarshal(rulesFile, &rules)
	if err != nil {
		fmt.Println("Error parsing rules.json:", err)
		return
	}

	// Read directory contents
	files, err := os.ReadDir(targetDir)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		ext := filepath.Ext(file.Name())

		for folder, extensions := range rules {
			for _, ruleExt := range extensions {
				if ext == ruleExt {
					destFolder := filepath.Join(targetDir, folder)
					destPath := filepath.Join(destFolder, file.Name())

					// Create folder if it doesn't exist
					os.MkdirAll(destFolder, os.ModePerm)

					// Move file
					oldPath := filepath.Join(targetDir, file.Name())
					err := os.Rename(oldPath, destPath)
					if err != nil {
						fmt.Println("Failed to move file:", err)
					} else {
						fmt.Println("Moved:", file.Name(), "→", folder)
					}
				}
			}
		}
	}
}
