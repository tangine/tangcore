//ff:type feature=tangdown type=model
//ff:what Rules — the compiled patterns of a .tgignore, in file order
package tgignore

// Rules is the compiled patterns of a .tgignore file, in file order
// (Compile); the last pattern that matches a path decides it (Ignored). The
// zero value ignores nothing.
type Rules []ignoreRule
