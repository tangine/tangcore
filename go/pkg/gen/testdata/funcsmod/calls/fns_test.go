package calls

// Funcs here would shadow the real registry if test files were read; it
// guards that CheckFuncs reads only non-test files.
var Funcs = 1
