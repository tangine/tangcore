//ff:type feature=tangdown type=model
//ff:what Definition — a tangdown:Definitions entry (constant or struct term)
package ast

// Definition is a single entry of the tangdown:Definitions section.
type Definition struct {
	Name     string   `json:"name"`
	Kind     DefKind  `json:"kind"`
	Value    string   `json:"value,omitempty"`    // ConstDef literal source ("650", "65°C")
	SpecRef  *Ref     `json:"specRef,omitempty"`  // `as` clause (`credit`.`Threshold`)
	Fields   []Field  `json:"fields,omitempty"`   // StructDef `has` clauses
	Strings  []string `json:"strings,omitempty"`  // StringListDef decoded items
	LoadType string   `json:"loadType,omitempty"` // FileSpecDef registry name
	FilePath string   `json:"filePath,omitempty"` // FileSpecDef source path
	Line     int      `json:"line"`
	Col      int      `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine  int      `json:"endLine,omitempty"` // line where the statement ends
	EndCol   int      `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	NameSpan Span     `json:"nameSpan,omitzero"`
}
