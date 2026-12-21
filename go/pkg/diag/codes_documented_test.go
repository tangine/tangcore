//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestCodesDocumented — compare the catalog with the documented codes and live Go constants
package diag

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestCodesDocumented(t *testing.T) {
	consts := codeConstants(t)
	if len(consts) == 0 {
		t.Fatal("no codes found")
	}
	doc, err := os.ReadFile("../../../DIAGNOSTICS.ko.md")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("codes.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Code, Name, Summary string
		Retired             bool
	}
	if err := yaml.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	pattern := regexp.MustCompile(`(?m)^\| (~~)?(TG[PVL]-\d{3})(~~)? \|`)
	for _, m := range pattern.FindAllStringSubmatch(string(doc), -1) {
		if _, exists := rows[m[2]]; exists || m[1] != m[3] {
			t.Errorf("duplicate or malformed documentation row for %s", m[2])
		}
		rows[m[2]] = m[1] != ""
	}
	for _, entry := range entries {
		code := entry.Code
		retired, ok := rows[code]
		if !ok || retired != entry.Retired {
			t.Errorf("%s missing, duplicated or inconsistent with DIAGNOSTICS.ko.md", code)
		}
		delete(rows, code)
		name, live := consts[code]
		if entry.Retired && (live || entry.Name != "") {
			t.Errorf("retired %s must have no constant", code)
		}
		if !entry.Retired && (!live || name != entry.Name || strings.TrimSpace(entry.Summary) == "") {
			t.Errorf("%s needs a summary and matching constant (Go %q, catalog %q)", code, name, entry.Name)
		}
		delete(consts, code)
	}
	for code := range rows {
		t.Errorf("documented %s missing from codes.yaml", code)
	}
	for code := range consts {
		t.Errorf("constant for %s missing from codes.yaml", code)
	}
}
