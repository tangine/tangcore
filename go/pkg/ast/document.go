//ff:type feature=tangdown type=model
//ff:what Document — the full AST of a parsed TANGEUL v0.3 file
package ast

// Document is the parsed AST of a single TANGEUL v0.3 markdown file.
type Document struct {
	Path            string       `json:"path,omitempty"`
	Package         string       `json:"package"` // tangdown:Subject package name (`this document is `d` of `p``): the Go package clause
	Subject         string       `json:"subject"` // tangdown:Subject document name, unique within the package
	Sees            []See        `json:"sees,omitempty"`
	Defs            []Definition `json:"defs,omitempty"`
	Rules           []InlineRule `json:"rules,omitempty"`
	AbstractCases   []Case       `json:"abstractCases,omitempty"` // required implementations, without graphs
	Systems         []System     `json:"systems,omitempty"`
	Cases           []Case       `json:"cases"`
	Provides        []Endpoint   `json:"provides,omitempty"`
	Internals       []Internal   `json:"internals,omitempty"`
	SubjectSpan     Span         `json:"subjectSpan,omitzero"`     // the tangdown:Subject statement
	PackageSpan     Span         `json:"packageSpan,omitzero"`     // the package name in it
	SubjectNameSpan Span         `json:"subjectNameSpan,omitzero"` // the document name in it
}
