package install

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"autogo/internal/resources"
)

var integrationCatalog resources.Catalog

func TestMain(main *testing.M) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "resolve install test source path")
		os.Exit(1)
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", "harness"))
	if err := os.Setenv(resources.ResourceRootEnvironment, root); err != nil {
		fmt.Fprintf(os.Stderr, "set test resource root: %v\n", err)
		os.Exit(1)
	}
	catalog, err := resources.Load(root, resources.DefaultLocale)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load test Harness pack: %v\n", err)
		os.Exit(1)
	}
	integrationCatalog = catalog
	os.Exit(main.Run())
}
