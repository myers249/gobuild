package executor

import (
	"fmt"
	"os"
	"os/exec"

	"gobuild/internal/analyzer"
	"gobuild/internal/cache"
)

func Execute(
	root string,
	packages []analyzer.Package,
	order []string,
	dirty []string,
	store *cache.Store,
	cachePath string,
) error {
	packageMap := make(map[string]analyzer.Package, len(packages))
	hashes := make(map[string]string, len(packages))
	dirtySet := make(map[string]bool, len(dirty))

	for _, p := range packages {
		packageMap[p.ImportPath] = p

		hash, err := cache.HashFiles(p.Dir, p.GoFiles)
		if err != nil {
			return fmt.Errorf("hashing %s: %w", p.ImportPath, err)
		}
		hashes[p.ImportPath] = hash
	}

	for _, path := range dirty {
		dirtySet[path] = true
	}

	for _, path := range order {
		if !dirtySet[path] {
			fmt.Printf("%-45s cached\n", path)
			continue
		}

		p, ok := packageMap[path]
		if !ok {
			return fmt.Errorf("package %q not found", path)
		}

		output, err := os.CreateTemp("", "gobuild-build-*")
		if err != nil {
			return fmt.Errorf("creating temporary build output: %w", err)
		}

		outputPath := output.Name()
		if err := output.Close(); err != nil {
			os.Remove(outputPath)
			return fmt.Errorf("closing temporary build output: %w", err)
		}
		defer os.Remove(outputPath)

		cmd := exec.Command("go", "build", "-o", outputPath, p.ImportPath)
		cmd.Dir = root

		result, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("building %s: %w\n%s", path, err, result)
		}

		fmt.Printf("%-45s built\n", path)
	}

	for path, hash := range hashes {
		store.Set(path, hash)
	}

	if err := store.Save(cachePath); err != nil {
		return fmt.Errorf("saving build cache: %w", err)
	}

	return nil
}

