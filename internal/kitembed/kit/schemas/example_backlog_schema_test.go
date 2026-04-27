package schemas_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatalf("go.mod not found from %s", wd)
		}
		wd = parent
	}
}

// CI (GitHub Actions) runs `go test ./...`; this keeps examples/multi-file-package
// aligned with tasks.schema.json (PRD §10, TASK-025).
func TestExampleMultiFileBacklogsMatchTasksSchema(t *testing.T) {
	root := moduleRoot(t)
	schemaPath := filepath.Join(root, "internal", "kitembed", "kit", "schemas", "tasks.schema.json")

	c := jsonschema.NewCompiler()
	sch, err := c.Compile(schemaPath)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}

	relPaths := []string{
		filepath.Join("examples", "multi-file-package", "tasks-platform.json"),
		filepath.Join("examples", "multi-file-package", "tasks-ui.json"),
	}
	for _, rel := range relPaths {
		t.Run(rel, func(t *testing.T) {
			p := filepath.Join(root, rel)
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			var doc any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			if err := sch.Validate(doc); err != nil {
				t.Fatal(err)
			}
		})
	}
}
