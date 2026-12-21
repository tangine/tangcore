//ff:type feature=tangdown type=model
//ff:what packageLoader — the DFS state of one package check: every package read, the active reference path, the load cycles found
package registry

import "github.com/tangine/tangcore/go/pkg/diag"

// packageLoader reads a package and, following the See references that name
// TANGDOWN packages, every package it reaches. pkgs caches each package by its
// absolute directory, so a package reached twice (a diamond) is read once;
// stack is the active reference path, so a reference back onto it is a load
// cycle, recorded in cycles (TGV-032) at the See that closes it.
type packageLoader struct {
	files  map[string][]string
	pkgs   map[string]*tangdownPackage
	stack  []*tangdownPackage
	cycles diag.List
}
