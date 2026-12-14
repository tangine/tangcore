//ff:func feature=tango type=validator control=sequence
//ff:what intervalNotPositiveDuration — rule: an every interval that is not a positive duration is a violation
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// intervalNotPositiveDuration is the general rule of intervalGraph: an
// `every` interval must be a duration gen accepts (normalizeInterval) and
// strictly positive.
func intervalNotPositiveDuration(ctx toulmin.Context, _ toulmin.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	d, ok := normalizeInterval(v.(string))
	if !ok || d <= 0 {
		return 1, nil
	}
	return -1, nil
}
