package analyzer

type Package struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	Imports    []string
}
