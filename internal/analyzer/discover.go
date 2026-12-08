package analyzer

import (
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
)

type goListPackage struct {
	Dir        string
	ImportPath string
	GoFiles    []string
	Imports    []string
	Module     struct {
		Main bool
	}
}

func Discover(root string) ([]Package, error) {
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var packages []Package
	decoder := json.NewDecoder(bytes.NewReader(out))

	for {
		var pack goListPackage
		err := decoder.Decode(&pack)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		pkg := Package{
			ImportPath: pack.ImportPath,
			Dir:        pack.Dir,
			GoFiles:    pack.GoFiles,
			Imports:    pack.Imports,
		}

		if pack.Module.Main {
			packages = append(packages, pkg)
		}
	}
	return packages, nil
}
