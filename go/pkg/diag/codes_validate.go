//ff:type feature=tangdown type=model
//ff:what validate codes — TGV-NNN, the diagnostic codes of validate.Validate (DIAGNOSTICS.ko.md §검증 규칙서)
package diag

// Validate diagnostic codes (TGV-NNN). DIAGNOSTICS.ko.md states each rule's
// condition, exceptions and grammar basis.
const (
	CodeNameProblem      = "TGV-001" // a backtick name with a bad form
	CodeDuplicateName    = "TGV-002" // the same name declared twice in one namespace
	CodeDefinitionFields = "TGV-003" // definition fields that do not fit its kind
	CodeRelativeFilePath = "TGV-004" // relative file path with no Document.Path
	CodeRuleForm         = "TGV-005" // rule without a host function
	CodeCheckingVsRule   = "TGV-006" // checking node that also has a same-name rule declaration
	CodeNodeRepeatsRule  = "TGV-007" // case node repeating predicate properties of its rule declaration
	CodeEdgeNode         = "TGV-008" // attack/supersede edge end that is not a node of the case
	CodeMissingCase      = "TGV-009" // referenced case that does not exist
	CodeUndeclaredAlias  = "TGV-010" // package alias not declared in tangdown:See
	CodeAliasIdent       = "TGV-011" // See alias that cannot be a Go import name
	CodeInterval         = "TGV-012" // every interval that is not a positive duration
	CodeUndefinedTerm    = "TGV-013" // with term not defined in tangdown:Definitions
	CodeTermNotSpec      = "TGV-014" // with term whose definition cannot produce a Spec
	// TGV-015 retired: exists binder of the removed condition rule.
	CodeUnitRange          = "TGV-016" // weight or force outside [0, 1] or too precise
	CodeCaseExec           = "TGV-017" // execution statement inside a case (and its legacy follow-ups)
	CodeBodyLegacy         = "TGV-018" // run/check or a non-do statement in a body
	CodeDoCondition        = "TGV-019" // unless/gate on an unconditional do, gate on unless
	CodeArgument           = "TGV-020" // malformed do or rule argument block
	CodeOutput             = "TGV-021" // malformed do output block
	CodeRuleArgPlace       = "TGV-022" // rule arguments on a checking node
	CodeSubjectPackage     = "TGV-023" // package name that is not a Go identifier, or is a keyword, main or _
	CodeNamelessIdentifier = "TGV-024" // name that leaves no Go identifier
	CodeIdentCollision     = "TGV-025" // two names that become the same Go identifier
	CodeNodeShadow         = "TGV-026" // node variable shadowing a later identifier in the case builder
	CodeCycle              = "TGV-027" // invalid terminal claim or checking, attack or supersede cycle
	CodeRefKind            = "TGV-028" // a TANGDOWN-package alias calls a function, or a Go-package alias judges a case
	CodePackageMismatch    = "TGV-029" // documents of one directory declare different package names
	CodePackageDuplicate   = "TGV-030" // a case, definition, rule or endpoint name declared by two documents of one package
	CodeDocumentDuplicate  = "TGV-031" // a document name declared twice in one package
	CodePackageLoad        = "TGV-032" // a referenced TANGDOWN package directory or its documents cannot be read
	CodeFuncsMissing       = "TGV-033" // a Go package called through a See alias declares no Funcs registry
	CodeFuncUnlisted       = "TGV-034" // an alias-qualified function is not listed in its package's Funcs
	CodeFuncKind           = "TGV-035" // a Funcs entry's kind (rule or do) is not the one its call site needs
	CodeFuncInName         = "TGV-036" // an argument name is not an in: name of the function's Usage
	CodeFuncOutName        = "TGV-037" // an output name is not an out: name of the function's Usage
	CodeReservedFileName   = "TGV-038" // the Go file generated from a document would get a reserved name
	CodeIgnoredPackage     = "TGV-039" // a See names a TANGDOWN package that .tgignore leaves out of the directory walk
	CodeFuncsLoad          = "TGV-040" // the Go package a See alias calls through cannot be located or parsed, or its Funcs cannot be read
	CodeContextReadOrder   = "TGV-041" // a body step reads a context key no earlier step writes or requires (nor the host provides)
)
