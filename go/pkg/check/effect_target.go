//ff:func feature=check type=util control=sequence
//ff:what EffectTarget — resolve either an executable path and endpoint or a subject-qualified name
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func EffectTarget(ctx tangine.Context, b tangine.Backing) error {
	registerCodecs()
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	endpoint, err := tangine.OptArg[string](ctx, b, "endpoint")
	if err != nil {
		return err
	}
	dir, err := tangine.OptArg[string](ctx, b, "dir")
	if err != nil {
		return err
	}
	if dir == "" {
		dir = "."
	}
	args := []string{path}
	if endpoint != "" {
		args = append(args, endpoint)
	}
	d, ep, err := resolveEffectsTarget(args, dir)
	if err != nil {
		return err
	}
	return b.Set(ctx, "target", effectTargetData{document: d, endpoint: ep})
}
