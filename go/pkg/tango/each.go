//ff:func feature=tango type=engine control=iteration dimension=1
//ff:what Each — execute one generated body per item, in input order
package tango

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"reflect"
)

// Each runs body in a fresh local scope for every item. Reads fall back to
// the parent. Local outputs last for one iteration. Referenced objects are shared.
func Each(ctx toulmin.Context, list, item string, body func(toulmin.Context) error) error {
	raw, _ := ctx.Get(list)
	xs := reflect.ValueOf(raw)
	if xs.Kind() != reflect.Slice && xs.Kind() != reflect.Array {
		return fmt.Errorf("each: %q must be a slice or array", list)
	}
	parent := toulmin.GoContext(ctx)
	for i := 0; i < xs.Len(); i++ {
		if err := parent.Err(); err != nil {
			return err
		}
		child := &eachContext{parent, toulmin.NewContext(), ctx, i}
		child.Set(item, xs.Index(i).Interface())
		if err := body(child); err != nil {
			return fmt.Errorf("each %s[%d]: %w", list, i, err)
		}
	}
	return nil
}
