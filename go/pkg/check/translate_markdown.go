//ff:func feature=check type=util control=iteration dimension=1
//ff:what translateMarkdown — translate Markdown statements and reparse before releasing the output
package check

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

func translateMarkdown(path string, src []byte, to string) ([]byte, error) {
	registerCodecs()
	target, ok := doc.LookupCodec(to)
	if !ok || (to != "ko" && to != "en") {
		return nil, fmt.Errorf("--to must be ko or en")
	}
	from, err := detectLocaleFile(path, src)
	if err != nil {
		return nil, err
	}
	parser, _ := doc.LookupCodec(from)
	// Surface Encode parses Markdown into an AST with byte spans. No stream codec is involved.
	parsed, err := parser.Encode(src, path)
	if err != nil {
		return nil, err
	}
	if from == to {
		return src, nil
	}
	edits := map[uint32]string{}
	for _, b := range parsed.Blocks {
		if b.Kind != doc.StmtBlock {
			continue
		}
		stmt, err := target.RenderStmt(parsed, b.Ref)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		edits[b.Span.Off] = stmt
	}
	lines := scan.ScanLines(src)
	_, sections := scan.ScanSections(lines)
	for _, sec := range sections {
		head := strings.TrimRight(lines[sec.HeaderNo-1].Text, " \t")
		edits[sec.HeaderSpan.Off] = strings.Replace(head, sec.Name, translatedKeyword(sec.Name), 1)
	}
	if err := translateLayouts(parsed, target, sections, edits); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, line := range lines {
		raw := src[line.Span.Off : line.Span.Off+line.Span.Len]
		if stmt, ok := edits[line.Span.Off]; ok {
			raw = replaceStatement(raw, stmt)
		}
		out.Write(raw)
	}
	translated, err := target.Encode(out.Bytes(), path)
	if err != nil {
		return nil, fmt.Errorf("translated %s: %w", path, err)
	}
	if !tangeul.EqualIgnoringLine(parsed.AST, translated.AST) {
		return nil, fmt.Errorf("%s: translated AST differs from input", path)
	}
	return out.Bytes(), nil
}
