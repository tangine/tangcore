//ff:func feature=tango type=parser control=sequence
//ff:what parseSeeItem — parse a single `see `alias` from `package`` entry
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseSeeItem parses "see `<alias>` from `<package_path>`".
func parseSeeItem(it item, path string) (ast.See, error) {
	rest, ok := takeKeyword(it.Text, "see")
	if !ok {
		return ast.See{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'see `alias` from `package`', got %q", it.Text)
	}
	alias, rest, aliasSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.See{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted alias after 'see'")
	}
	rest, ok = takeKeyword(rest, "from")
	if !ok {
		return ast.See{}, errAt(path, it.Line, diag.CodeSyntax, "expected 'from' after alias")
	}
	pkg, rest, pkgSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.See{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted package path after 'from'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.See{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	if err := rejectChildren(it, path); err != nil {
		return ast.See{}, err
	}
	if msg, bad := seePathProblem(pkg); bad {
		return ast.See{}, errAt(path, it.Line, diag.CodeSeePath, "%s", msg)
	}
	s := ast.See{Alias: alias, Package: pkg, Line: it.Line, AliasSpan: aliasSpan, PackageSpan: pkgSpan}
	s.Col, s.EndLine, s.EndCol = stmtPos(it)
	return s, nil
}
