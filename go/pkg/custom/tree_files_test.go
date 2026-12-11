//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what treeFiles — 시험용: "-- 경로 --" 머리줄로 나뉜 예시 글을 경로→내용 맵으로(머리줄이 없으면 nil)
package custom

import "strings"

// treeFiles splits an example written as "-- <path> --" header lines,
// each followed by that file's content, into a path → content map. Text
// that does not start with a header is not a tree: nil.
func treeFiles(s string) map[string]string {
	if !strings.HasPrefix(s, "-- ") {
		return nil
	}
	files, name := map[string]string{}, ""
	for _, line := range strings.SplitAfter(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- ") && strings.HasSuffix(trimmed, " --") {
			name = strings.TrimSuffix(strings.TrimPrefix(trimmed, "-- "), " --")
			files[name] = ""
			continue
		}
		files[name] += line
	}
	return files
}
