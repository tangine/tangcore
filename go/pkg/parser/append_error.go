//ff:func feature=tangdown type=parser control=selection pattern=error-collection
//ff:what appendError — add an error to a collection, flattening errorLists and skipping nil
package parser

// appendError appends err to errs: nil is skipped and an *errorList is
// flattened into its members, so nested collections stay one flat list.
func appendError(errs []error, err error) []error {
	switch e := err.(type) {
	case nil:
		return errs
	case *errorList:
		return append(errs, e.errs...)
	}
	return append(errs, err)
}
