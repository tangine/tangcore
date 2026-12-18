//ff:func feature=tango type=util control=sequence
//ff:what WriteDoc — serialize a Doc as one GEUL DOC: HEAD Meta, BODY records, END
package stream

import (
	"errors"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// WriteDoc serializes d as exactly one GEUL t002 document (GEUL t002 TOULMIN
// 문서): DOC-*, the HEAD Meta, BODY, the SOURCE and statement records, END.
// The SPAN width is the narrowest that holds the source length; Edge Ids and
// REFs are LOCAL Reference records in minimal words, so no id width is declared.
// A supersede chain head not followed by its expansion (checkChains) and two
// statements for one AST element (checkUniqueRefs) are refused.
func WriteDoc(d *doc.Doc) ([]byte, error) {
	if d == nil || d.AST == nil {
		return nil, errors.New("tangeul/stream: WriteDoc on nil Doc or AST")
	}
	if len(d.AST.Systems) > 0 {
		return nil, errors.New("tangeul/stream: systems require Markdown generation")
	}
	if len(d.AST.AbstractCases) > 0 {
		return nil, errors.New("tangeul/stream: abstract case declarations require Markdown package generation")
	}
	for _, c := range d.AST.Cases {
		for _, a := range c.Attacks {
			if a.Growth != nil || a.Decay != nil || a.Recovery != nil {
				return nil, errors.New("tangeul/stream: tick rates require Markdown generation")
			}
		}
		if c.Retention != nil || c.AllowCycles != nil || c.Alpha != 0 || c.N != 0 || c.AlphaRef != nil || c.NRef != nil {
			return nil, errors.New("tangeul/stream: case properties require Markdown generation")
		}
	}
	if err := checkChains(d.AST); err != nil {
		return nil, err
	}
	if err := checkUniqueRefs(d); err != nil {
		return nil, err
	}
	tt, err := assignTIDs(d)
	if err != nil {
		return nil, err
	}
	body, err := emitBody(d, tt, toulmin.Wire{Span: core.MinWidth(uint64(len(d.Source)))})
	if err != nil {
		return nil, err
	}
	head := emitHead(d.Locale)
	end, _ := core.EncodeRecord(core.Record{Kind: core.KindMeta, Codec: core.MetaEnd})
	return core.PutWords(core.WrapDocument(append(append(head, body...), end...))), nil
}
