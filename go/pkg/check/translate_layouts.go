//ff:func feature=check type=util control=iteration dimension=2
//ff:what translateLayouts — translate each headers and system phases anchored outside ordinary statements
package check

import (
	"fmt"
	"strings"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

func translateLayouts(d *doc.Doc, target doc.Codec, sections []scan.Section, edits map[uint32]string) error {
	byLine := map[int]string{}
	for _, ep := range d.AST.Provides {
		for _, exec := range ep.Execs {
			for _, each := range exec.Each {
				text := "for each `" + each.Item + "` in ctx[\"" + each.List + "\"]"
				if target.Locale() == "ko" {
					text = "맥락[\"" + each.List + "\"] 의 각 `" + each.Item + "` 에 대하여"
				}
				byLine[each.Line] = text
			}
		}
	}
	for _, s := range d.AST.Systems {
		name := "`" + s.Name + "`"
		byLine[s.Line] = fmt.Sprintf("System %s runs for at most %d ticks", name, s.MaxTicks)
		if target.Locale() == "ko" {
			byLine[s.Line] = fmt.Sprintf("%s 시스템은 최대 %d틱 동안", name, s.MaxTicks)
		}
		// System actions use the same Do grammar as a Provides body. Render a temporary
		// statement view, leaving the parsed document and its grammar untouched.
		for _, exec := range append(append([]ast.Exec{}, s.Observations...), s.Actions...) {
			view := &doc.Doc{AST: &ast.Document{Provides: []ast.Endpoint{{Execs: []ast.Exec{exec}}}}}
			text, err := target.RenderStmt(view, doc.StmtRef{Sec: toulmin.SectionProvides, Path: []int{0, 3, 0}})
			if err != nil {
				return err
			}
			byLine[exec.Line] = text
		}
	}
	for _, sec := range sections {
		if sec.Name != "시스템" && sec.Name != "Systems" {
			continue
		}
		items, _ := scan.ScanItems(sec.Lines)
		for len(items) > 0 {
			it := items[0]
			items = items[1:]
			if it.Struck {
				continue
			}
			items = append(items, it.Children...)
			if _, set := byLine[it.No]; set {
				continue
			}
			if !it.Ordered {
				byLine[it.No] = translatedKeyword(it.Text)
				continue
			}
			first, last := strings.Index(it.Text, "`"), strings.LastIndex(it.Text, "`")
			if first < 0 || first >= last {
				return fmt.Errorf("%s:%d: invalid judgment", d.AST.Path, it.No)
			}
			name := it.Text[first : last+1]
			if target.Locale() == "ko" {
				byLine[it.No] = name + " 판정한다"
				if strings.HasPrefix(it.Text, "stop if ") {
					byLine[it.No] = name + " 이면 종료한다"
				}
			} else {
				byLine[it.No] = "judge " + name
				if strings.HasSuffix(it.Text, " 종료한다") {
					byLine[it.No] = "stop if " + name
				}
			}
		}
	}
	for _, sec := range sections {
		for _, l := range sec.Lines {
			if v, ok := byLine[l.No]; ok {
				edits[l.Span.Off] = v
			}
		}
	}
	return nil
}
