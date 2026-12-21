//ff:func feature=tangdown type=engine control=sequence
//ff:what TestEachStream — a mock Model owns page boundaries and continuation checks
package tangdown

import (
	"context"
	"errors"
	"github.com/tangine/tangine/go/pkg/tangine"
	"reflect"
	"testing"
)

func TestEachStream(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	defer cancel()
	ctx := &struct {
		context.Context
		*tangine.MapContext
	}{parent, tangine.NewContext()}
	ctx.Set("item", 0)
	pages := map[string]string{"first": "empty", "empty": "last", "last": ""}
	rows := map[string]int{"first": 1, "last": 2}
	cycle := errors.New("repeated continuation token")
	opened, closed := 0, 0
	stream := func(c context.Context, yield func(any) error) error {
		opened++
		defer func() { closed++ }()
		seen := map[string]bool{}
		for token := "first"; token != ""; token = pages[token] {
			if seen[token] {
				return cycle
			}
			seen[token] = true
			if err := c.Err(); err != nil {
				return err
			}
			n, ok := rows[token]
			if !ok {
				continue
			}
			if err := yield(n); err != nil {
				return err
			}
		}
		return nil
	}
	ctx.Set("xs", stream)
	var got []int
	body := func(child tangine.Context) error {
		if _, ok := child.Get("tmp"); ok {
			t.Fatal("scope leak")
		}
		child.Set("tmp", true)
		n, _ := child.Get("item")
		got = append(got, n.(int))
		return nil
	}
	if err := Each(ctx, "xs", "item", body); err != nil || !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatal(err, got)
	}
	if n, _ := ctx.Get("item"); n != 0 {
		t.Fatal(n)
	}
	pages["last"] = "empty"
	if err := Each(ctx, "xs", "item", body); !errors.Is(err, cycle) {
		t.Fatal(err)
	}
	stop := errors.New("stop")
	if err := Each(ctx, "xs", "item", func(tangine.Context) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if err := Each(ctx, "xs", "item", func(tangine.Context) error { cancel(); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Each(ctx, "xs", "item", body); !errors.Is(err, context.Canceled) || opened != 4 || closed != opened {
		t.Fatal(err, opened, closed)
	}
}
