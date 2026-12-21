//ff:type feature=tangdown type=model
//ff:what dec — the Reader's state: AST under construction, wire widths, Edge Id registry and resolution maps
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// dec is the state threaded through the Reader. ast and blocks are the Doc under
// construction; wire is the document's declared field widths; seen records every
// Edge Id read so a duplicate is rejected; texts maps TEXT Edge Ids to their
// strings; nodeName/nodeType recover a node's spelling and kind for reference
// resolution; funcRef resolves materialized function references;
// caseByTID/epByTID/trByTID/defByTID map a declaring node's Edge Id to its AST
// index for routing body statements. curCase is the open case index (-1 outside
// a case). checkFixups/execCaseFixups defer the two forward case-name
// references (`checking`, `run`) until every case name is known; late defers
// every other node-name reference (edges may precede their nodes in a case).
type dec struct {
	ast    *ast.Document
	blocks []doc.Block
	wire   tangine.Wire
	seen   map[tangine.TID]bool

	texts    map[tangine.TID]string
	nodeName map[tangine.TID]string
	nodeType map[tangine.TID]tangine.NodeType
	funcRef  map[tangine.TID]funcInfo

	caseByTID map[tangine.TID]int
	epByTID   map[tangine.TID]int
	trByTID   map[tangine.TID]int
	defByTID  map[tangine.TID]int

	curCase        int
	checkFixups    []nameFixup
	execCaseFixups []nameFixup
	late           []lateName
}
