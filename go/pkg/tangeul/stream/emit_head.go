//ff:func feature=tangdown type=util control=sequence
//ff:what emitHead — the HEAD Meta records of a TANGEUL document plus the BODY marker
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// emitHead encodes the HEAD of a TANGEUL document (GEUL t002 TOULMIN 문서):
// SPEC-VERSION as its bare unsigned integer, PROFILE as a UTF8-TEXT Value, DEFAULT-LANGUAGE only when the
// authoring locale is known, then the BODY marker. No width is declared: Edge
// Ids are LOCAL Reference records sized by their own Length. The Meta records
// are a few words, so encoding them cannot fail.
func emitHead(locale string) []core.Word {
	out, _ := core.EncodeRecord(core.EncodeSpecVersion(tangine.SpecVersion))
	prof, _ := metaRecord(core.MetaProfile, core.EncodeBytesValue(core.CodecUTF8TextEven, []byte(tangine.ProfileString())))
	out = append(out, prof...)
	if locale != "" {
		lang, _ := metaRecord(core.MetaDefaultLanguage, core.EncodeBytesValue(core.CodecLanguageBCP47Even, []byte(locale)))
		out = append(out, lang...)
	}
	body, _ := core.EncodeRecord(core.Record{Kind: core.KindMeta, Codec: core.MetaBody})
	return append(out, body...)
}
