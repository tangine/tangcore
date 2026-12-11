//ff:func feature=cli type=command control=sequence
//ff:what packageDirs — the TANGO package directories under root that tango check md and tango gen walk (.tgignore applied)
package tangocli

// packageDirs returns the TANGO package directories under root that
// walkPackages keeps — those .tgignore does not leave out.
func packageDirs(root string) []string {
	kept, _ := walkPackages(root)
	return kept
}
