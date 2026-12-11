//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what writeExample — 시험용: codes.yaml 예시 파일 트리를 쓴다(go.mod가 있으면 모듈 트리 그대로, 없으면 specs 폴더의 internal/ 아래)하고 ParseDir에 줄 경로를 돌려준다
package custom

import "testing"

// writeExample writes the file tree of a codes.yaml example and returns
// the path to give ParseDir: a tree holding go.mod is a module written as
// it is; any other tree goes under internal/ of a specs folder
// (manifest.yaml), which is returned.
func writeExample(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, ok := files["go.mod"]; ok {
		return writeTree(t, files)
	}
	specs := map[string]string{manifestFile: ""}
	for name, body := range files {
		specs[internalDir+"/"+name] = body
	}
	return writeTree(t, specs)
}
