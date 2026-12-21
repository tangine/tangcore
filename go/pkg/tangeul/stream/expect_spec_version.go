//ff:func feature=tangdown type=util control=sequence
//ff:what expectSpecVersion — require Meta SPEC-VERSION to name the spec this build reads
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// expectSpecVersion requires r, Meta SPEC-VERSION, to carry tangine.SpecVersion
// as its bare unsigned integer.
func expectSpecVersion(r core.Record) error {
	v, err := core.DecodeSpecVersion(r)
	if err != nil {
		return err
	}
	if v != tangine.SpecVersion {
		return fmt.Errorf("tangeul/stream: SPEC-VERSION is 0x%04x, this build reads 0x%04x", v, tangine.SpecVersion)
	}
	return nil
}
