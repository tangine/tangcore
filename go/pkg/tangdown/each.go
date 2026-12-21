//ff:func feature=tangdown type=engine control=iteration dimension=1
//ff:what Each — execute one generated body per item, in input order
package tangdown

import (
	"context"
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"reflect"
)

// Each runs body in a fresh local scope for every item. Reads fall back to
// the parent. Local outputs last for one iteration. Referenced objects are shared.
// A stream is a synchronous func(context.Context, func(any) error) error.
// The Model owns pagination, termination, cancellation and resource cleanup.
// It must stop on the first callback error and return that error.
func Each(ctx tangine.Context, list, item string, body func(tangine.Context) error) error {
	raw, _ := ctx.Get(list)
	parent := tangine.GoContext(ctx)
	if err := parent.Err(); err != nil {
		return err
	}
	i := 0
	visit := func(value any) error {
		if err := parent.Err(); err != nil {
			return err
		}
		child := &eachContext{parent, tangine.NewContext(), ctx, i}
		child.Set(item, value)
		if err := body(child); err != nil {
			return fmt.Errorf("each %s[%d]: %w", list, i, err)
		}
		i++
		return nil
	}
	if stream, ok := raw.(func(context.Context, func(any) error) error); ok {
		if stream == nil {
			return fmt.Errorf("each: %q is nil", list)
		}
		if err := stream(parent, visit); err != nil {
			return fmt.Errorf("each %s: %w", list, err)
		}
		return parent.Err()
	}
	xs := reflect.ValueOf(raw)
	if xs.Kind() != reflect.Slice && xs.Kind() != reflect.Array {
		return fmt.Errorf("each: %q must be a slice or array or stream", list)
	}
	for j := 0; j < xs.Len(); j++ {
		if err := visit(xs.Index(j).Interface()); err != nil {
			return err
		}
	}
	return parent.Err()
}
