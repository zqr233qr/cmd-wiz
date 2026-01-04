package history

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GetHistoryCommands reads shell history and returns a list of commands
// sorted by newest first, deduplicated.
func GetHistoryCommands() ([]string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Try Zsh history first (macOS default), then Bash
	zshHist := filepath.Join(homeDir, ".zsh_history")
	bashHist := filepath.Join(homeDir, ".bash_history")

	var rawLines []string

	if _, err := os.Stat(zshHist); err == nil {
		rawLines, err = readLines(zshHist)
		if err != nil {
			return nil, err
		}
	} else if _, err := os.Stat(bashHist); err == nil {
		rawLines, err = readLines(bashHist)
		if err != nil {
			return nil, err
		}
	} else {
		return []string{}, fmt.Errorf("no history file found")
	}

	return processHistory(rawLines), nil
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	// Handle potentially large history lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func processHistory(rawLines []string) []string {
	seen := make(map[string]bool)
	var commands []string

	// Process from end (newest) to start
	for i := len(rawLines) - 1; i >= 0; i-- {
		line := rawLines[i]
		cleanCmd := parseLine(line)

		if cleanCmd == "" {
			continue
		}

		if !seen[cleanCmd] {
			seen[cleanCmd] = true
			commands = append(commands, cleanCmd)
		}
	}

	return commands
}

func parseLine(line string) string {
	// Zsh extended history format: : 1678900000:0;git commit...
	if strings.HasPrefix(line, ":") {
		parts := strings.SplitN(line, ";", 2)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[1])
		}
	}
	
	// Bash timestamps usually start with #, but we might just see the command on the next line.
	// Simple bash history is just the command.
	// For MVP, we assume non-Zsh lines are direct commands or we ignore complex Bash timestamp handling for now.
	if strings.HasPrefix(line, "#") {
		return "" // Skip timestamp lines in bash history if present
	}

	return strings.TrimSpace(line)
}
