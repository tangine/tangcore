//ff:func feature=cli type=command control=sequence
//ff:what defaultIgnorePatterns — the patterns ignored before .tgignore's own (none yet; the one place to turn default exclusions on)
package tangocli

// defaultIgnorePatterns returns the .tgignore patterns every directory walk
// applies before the lines of the given directory's .tgignore (which can
// re-include with "!"). There are none: whether directories starting with "."
// or "_", or testdata, are left out by default is not decided; this is the one
// place that would turn it on.
func defaultIgnorePatterns() []string {
	return nil
}
