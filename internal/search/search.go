package search

import (
	"bufio"
	"os"
	"strings"

	"gorep/internal/cli"
)

func Run(cfg cli.Config) ([]string, error) {
	file, err := os.Open(cfg.File)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if match(line, cfg.Pattern, cfg.IgnoreCase) {
			results = append(results, line)
		}
	}

	return results, scanner.Err()
}

func match(line, pat string, ignoreCase bool) bool {
	if ignoreCase {
		line = strings.ToLower(line)
		pat = strings.ToLower(pat)
	}

	return strings.Contains(line, pat)
}
