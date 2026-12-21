// Package tgignore reads .tgignore files: gitignore-format patterns, matched
// the way git matches them (the same syntax and behaviour as filefunc's
// .ffignore), that leave directories out of the TANGDOWN package walk of
// `tangdown check md <dir>` and `tangdown gen <dir>`.
//
// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.
package tgignore
