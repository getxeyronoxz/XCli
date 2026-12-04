package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/getxeyronoxz/xcli/internal/config"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/logging"
)

// GetCoderPrompt returns the system prompt of the single build agent.
func GetCoderPrompt(provider models.ModelProvider) string {
	basePrompt := CoderPrompt(provider)

	// Add context from project-specific instruction files if they exist
	contextContent := getContextFromPaths()
	logging.Debug("Context content", "Context", contextContent)
	if contextContent != "" {
		return fmt.Sprintf("%s\n\n# Project-Specific Context\n Make sure to follow the instructions in the context below\n%s", basePrompt, contextContent)
	}
	return basePrompt
}

// GetTitlePrompt returns the system prompt used to generate session titles.
func GetTitlePrompt(provider models.ModelProvider) string {
	return TitlePrompt(provider)
}

// GetSummarizerPrompt returns the system prompt used to compact a session.
func GetSummarizerPrompt(provider models.ModelProvider) string {
	return SummarizerPrompt(provider)
}

var (
	onceContext    sync.Once
	contextContent string
)

func getContextFromPaths() string {
	onceContext.Do(func() {
		var (
			cfg          = config.Get()
			workDir      = cfg.WorkingDir
			contextPaths = cfg.ContextPaths
		)

		contextContent = processContextPaths(workDir, contextPaths)
	})

	return contextContent
}

func processContextPaths(workDir string, paths []string) string {
	processedFiles := make(map[string]bool)
	results := make([]string, 0)

	appendFile := func(path string) {
		lowerPath := strings.ToLower(path)
		if processedFiles[lowerPath] {
			return
		}
		processedFiles[lowerPath] = true
		if result := processFile(path); result != "" {
			results = append(results, result)
		}
	}

	for _, path := range paths {
		if strings.HasSuffix(path, "/") {
			_ = filepath.WalkDir(filepath.Join(workDir, path), func(filePath string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				appendFile(filePath)
				return nil
			})
			continue
		}
		appendFile(filepath.Join(workDir, path))
	}

	return strings.Join(results, "\n")
}

func processFile(filePath string) string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	return "# From:" + filePath + "\n" + string(content)
}
