//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what Parse — reads a .tgignore file into its pattern lines, without blank lines and comments (none when the file is absent)
//ff:why as gitignore specifies, leading spaces are kept and only unescaped trailing spaces are removed
package tgignore

import (
	"os"
	"strings"
)

// Parse reads the .tgignore file at path and returns its pattern lines in
// order. Blank lines and lines starting with '#' are skipped; unescaped
// trailing spaces are removed. A file that cannot be read (none there) gives
// nil — nothing is ignored.
func Parse(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var patterns []string
	for _, line := range strings.Split(string(data), "\n") {
		line = trimIgnoreTrailingSpaces(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}
