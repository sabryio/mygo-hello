package main_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The dependency rule, checked rather than described: the domain and the use
// cases must not reach the toolkit, directly or through anything they import.
// If someone makes a use case open a window, this fails.
func TestUseCasesDoNotImportTheFramework(t *testing.T) {
	for _, pkg := range []string{"./greeting", "./hello"} {
		out, err := exec.Command("go", "list", "-deps", pkg).CombinedOutput()
		if err != nil {
			t.Fatalf("go list -deps %s: %v\n%s", pkg, err, out)
		}
		if deps := string(out); strings.Contains(deps, "github.com/egoist/mygo") {
			t.Errorf("%s imports the toolkit:\n%s", pkg, deps)
		}
	}
}

// And the adapter is the only package that may: it is the one that draws.
func TestTheAdapterImportsTheFramework(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "./native").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps ./native: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "github.com/egoist/mygo/ui") {
		t.Error("./native does not import the toolkit, so nothing draws the window")
	}
}
