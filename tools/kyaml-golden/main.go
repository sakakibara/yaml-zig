// Runs sigs.k8s.io/yaml/kyaml v1.6.0 on tests/kyaml/*.yaml and writes
// its *.kyaml and *.compact.kyaml output to the directory given as the
// only argument. go.mod lives here, so run it from the repo root as:
//
//	go -C tools/kyaml-golden run . "$PWD/kyaml-v1.6.0"
//	diff -r -x '*.yaml' kyaml-v1.6.0 tests/kyaml
//
// The output directory is resolved from tools/kyaml-golden, so pass an
// absolute path. The checked-in fixtures differ from v1.6.0 on purpose;
// the diff should show only the differences the README lists.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sigs.k8s.io/yaml/kyaml"
)

const inputs = "../../tests/kyaml"

func main() {
	if len(os.Args) != 2 {
		fatal(fmt.Errorf("usage: go -C tools/kyaml-golden run . OUT_DIR"))
	}
	out := os.Args[1]
	if err := os.MkdirAll(out, 0o755); err != nil {
		fatal(err)
	}
	entries, err := os.ReadDir(inputs)
	if err != nil {
		fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".yaml") {
			continue
		}
		in, err := os.ReadFile(filepath.Join(inputs, name))
		if err != nil {
			fatal(err)
		}
		base := strings.TrimSuffix(name, ".yaml")
		if err := write(out, base+".kyaml", in, false); err != nil {
			fatal(fmt.Errorf("%s: %w", name, err))
		}
		if err := write(out, base+".compact.kyaml", in, true); err != nil {
			fatal(fmt.Errorf("%s compact: %w", name, err))
		}
	}
}

func write(dir, name string, in []byte, compact bool) error {
	var buf bytes.Buffer
	enc := kyaml.Encoder{Compact: compact}
	if err := enc.FromYAML(bytes.NewReader(in), &buf); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
