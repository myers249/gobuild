# gobuild

A small educational project exploring dependency analysis and incremental build planning for Go projects.

`gobuild` discovers Go packages, constructs a dependency graph, determines a dependency-first build order, and uses source file hashes to identify packages that need rebuilding.

Actual compilation is delegated to Go's native `go build` command.

## How It Works

The project is organized into a few main components:

- **Analyzer:** Discovers packages and their dependencies using `go list`.
- **Graph:** Provides a generic directed graph implementation with DFS, topological sorting, and graph reversal.
- **Buildgraph:** Constructs a dependency graph from discovered packages.
- **Planner:** Determines build order and identifies packages requiring rebuilding.
- **Cache:** Stores SHA-256 hashes of package source files in a JSON file.
- **Executor:** Invokes `go build` for packages identified by the planner.

When a package changes, the planner marks that package and its transitive dependents for rebuilding.

## Usage

Build the executable:

```bash
go build -o gobuild ./cmd/gobuild
```

Run it from the root of a Go project:

```bash
/path/to/gobuild
```

Or specify a project directory:

```bash
/path/to/gobuild /path/to/project
```

The first run builds all discovered packages. Subsequent runs use the cache to determine which packages need rebuilding.

## Tests

Run the test suite:

```bash
go test ./...
```

## Limitations

This project is intended to explore dependency graphs, incremental build planning, and build caching. It is not intended to replace Go's native build system.

The cache uses a simplified model of build inputs. It hashes package Go source files, but does not account for every factor that can affect a Go build, including build tags, cgo, generated files, compiler flags, environment variables, embedded assets, and changes to the Go toolchain.

Compilation is handled by `go build`, which maintains its own build cache and dependency management.
