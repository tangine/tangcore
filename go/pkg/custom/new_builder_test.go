//ff:func feature=custom type=test-helper control=sequence
//ff:what newBuilder — 시험용: 빈 pkgBuilder(참조 경로 internal/p)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// newBuilder returns an empty builder for package internal/p.
func newBuilder() *pkgBuilder {
	return &pkgBuilder{pkg: Package{Path: "internal/p"}, names: map[string]diagnostic.Pos{}, fns: map[string]topFunc{}}
}
