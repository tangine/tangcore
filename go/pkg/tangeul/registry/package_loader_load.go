//ff:func feature=tangdown type=util control=sequence
//ff:what packageLoader.load — reads a package directory once and, depth first, every TANGDOWN package its documents refer to
package registry

// load returns the package of directory dir (reported as dir, identified by
// its absolute path abs), reading it on first use (readPackage) and then,
// with the package on the active reference path, every TANGDOWN package its
// documents' See references reach (linkSees). A package already read is
// returned from the cache: a diamond reads it once, and a reference back onto
// the active path is a load cycle (linkSee) rather than a new read.
func (l *packageLoader) load(dir, abs string) *tangdownPackage {
	if p, ok := l.pkgs[abs]; ok {
		return p
	}
	var p *tangdownPackage
	if files, ok := l.files[abs]; ok {
		p = readSources(dir, abs, files)
	} else {
		p = readPackage(dir, abs)
	}
	l.pkgs[abs] = p
	l.stack = append(l.stack, p)
	l.linkSees(p)
	l.stack = l.stack[:len(l.stack)-1]
	return p
}
