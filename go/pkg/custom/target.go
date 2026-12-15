//ff:type feature=custom type=model
//ff:what target — 검사 대상의 갈래: specs/internal 배치 규칙을 쓰는지, tangostd 모듈(std)인지, 모듈 경로와 그 안의 상대 경로
package custom

// target is what ParseDir learned about its PATH before reading it.
//
// layout is the specs/internal layout of yongol (PATH is a specs folder
// or its internal folder): a .go file directly in the root is TSP-003, a
// file that is neither .go nor .md is TSP-004, a folder without a package
// is TSV-002, and a package's Path is internal/<folder path>. Without it
// PATH is a package folder or a tree of them: the root may be a package,
// other files are not looked at, and a package's Path is its import path
// (module + folder) or, outside a module, its slash path below PATH.
//
// std is true outside the specs layout when the nearest go.mod declares a
// standard module or a module below it. The database rules (TSV-012, TSV-013) run
// and the custom I/O rule (TSV-011) does not. module is that go.mod's
// module path ("" when none) and modRel the slash path of the root
// below the module folder ("" at the module folder).
type target struct {
	layout bool
	std    bool
	module string
	modRel string
}
