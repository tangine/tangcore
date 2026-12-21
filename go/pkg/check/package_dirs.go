//ff:func feature=check type=command control=sequence
//ff:what packageDirs — the TANGDOWN package directories under root that tangdown check md and tangdown gen walk (.tgignore applied)
package check

// packageDirs returns the TANGDOWN package directories under root that
// walkPackages keeps — those .tgignore does not leave out.
func packageDirs(root string) []string {
	kept, _ := walkPackages(root)
	return kept
}
