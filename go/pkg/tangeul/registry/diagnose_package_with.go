//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what DiagnosePackageWith — the package check of DiagnosePackage, told what the host provides (PackageOptions)
package registry

import "github.com/toulminhq/tangocore/go/pkg/diag"

// DiagnosePackageWith is DiagnosePackage with opts: opts.HostKeys are the
// context keys the host puts in before a body runs, which the context read
// order check (TGV-041) takes as there from the first step. DiagnosePackage
// is DiagnosePackageWith with the zero PackageOptions (host keys unknown).
func DiagnosePackageWith(dir string, opts PackageOptions) diag.List {
	_, diags := checkPackage(dir, opts)
	return diags
}
