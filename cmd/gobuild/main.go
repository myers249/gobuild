package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gobuild/internal/analyzer"
	"gobuild/internal/cache"
	"gobuild/internal/executor"
	"gobuild/internal/planner"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gobuild:", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	if len(os.Args) > 1 {
		root, err = filepath.Abs(os.Args[1])
		if err != nil {
			return fmt.Errorf("resolving project root: %w", err)
		}
	}

	packages, err := analyzer.Discover(root)
	if err != nil {
		return fmt.Errorf("discovering packages: %w", err)
	}

	storePath := filepath.Join(root, ".gobuild", "cache.json")

	store, err := cache.Load(storePath)
	if err != nil {
		return fmt.Errorf("loading cache: %w", err)
	}

	order, err := planner.BuildOrder(packages)
	if err != nil {
		return fmt.Errorf("planning build order: %w", err)
	}

	dirty, err := planner.IncrementalBuildOrder(packages, store)
	if err != nil {
		return fmt.Errorf("planning incremental build: %w", err)
	}

	return executor.Execute(root, packages, order, dirty, store, storePath)
}
