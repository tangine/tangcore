//ff:type feature=tangdown type=model
//ff:what parse codes — TGP-NNN, the diagnostic codes of the EN and KO parsers (DIAGNOSTICS.ko.md §파싱)
package diag

// Parse diagnostic codes (TGP-NNN). The English parser (pkg/parser) and the
// Korean parser (pkg/codec/ko) report the same code for the same problem.
// DIAGNOSTICS.ko.md lists what each code covers.
const (
	CodeSectionHeader     = "TGP-001" // malformed `## tangdown:` header
	CodeUnknownSection    = "TGP-002" // unknown section name (or the other locale's)
	CodeDuplicateSection  = "TGP-003" // section written twice
	CodeSectionOrder      = "TGP-004" // section out of order
	CodeRequiredSection   = "TGP-005" // missing Subject, none of Cases/Provides/Internal, or a required item
	CodeUnreadableLine    = "TGP-006" // a line in a section that is neither blank nor a list item
	CodeListIndent        = "TGP-007" // sibling list items indented differently
	CodeListNumber        = "TGP-008" // numbered list not 1, 2, 3, … without gaps
	CodeOrderedBody       = "TGP-009" // `- ` item in a numbered (ordered) body
	CodeNoNestedItems     = "TGP-010" // nested items under a statement that takes none
	CodeNestedItemsNeeded = "TGP-011" // block head without the nested items it needs
	CodeNameForm          = "TGP-012" // backtick name with a bad form
	CodeUnknownStatement  = "TGP-013" // item matches no statement form of its section
	CodeSyntax            = "TGP-014" // a recognized statement misses or misplaces an element
	CodeTrailingText      = "TGP-015" // text left over around a complete statement
	CodeNumber            = "TGP-016" // number out of range or too precise (weight, force, percent)
	CodeLiteral           = "TGP-017" // definition value literal breaks the quoting rule (KO)
	CodeDefinitionValue   = "TGP-018" // JSON string list or file path of a definition is malformed
	CodeArgBlock          = "TGP-019" // do argument/output block or rule argument block is malformed
	CodeRemovedForm       = "TGP-020" // a removed form (do/run/undo in a case, run/check/undo in a body, old output form, condition rule)
	CodeGatePlace         = "TGP-021" // certainty gate where it cannot go
	CodeSupersedeChain    = "TGP-022" // supersede chain with too few or repeated names
	// TGP-023 retired: reserved quantifier of the removed condition rule.
	CodeOwnership = "TGP-024" // property written on the wrong owner (weight on a rule, checking in a rule)
	// TGP-025 retired: host-call marker of the removed condition rule.
	CodeSeePath = "TGP-026" // See path written as a Go import path (domain first element) instead of a logical path
)
