package context

import (
	"os"
	"strings"
)

// Context holds information about the current shell environment
type Context struct {
	Pwd   string
	Files []string
}

// GetContext returns the current directory and file list
func GetContext() (*Context, error) {
	pwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	files, err := getFileList(pwd)
	if err != nil {
		return nil, err
	}

	return &Context{
		Pwd:   pwd,
		Files: files,
	}, nil
}

func getFileList(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		// Skip hidden files to reduce noise, unless explicitly requested (TODO)
		if !strings.HasPrefix(name, ".") {
			files = append(files, name)
		}
	}
	
	// Limit to top 50 files to avoid token overflow
	if len(files) > 50 {
		files = files[:50]
	}

	return files, nil
}
