package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// View is a dumb renderer. It observes the view model and maps its state
// enums to user-visible text on the given streams.
type View struct {
	vm *ViewModel
}

// NewView builds a view bound to a view model.
func NewView(vm *ViewModel) *View {
	return &View{vm: vm}
}

// Render writes the current view-model state to stdout/stderr and returns
// the process exit code.
func (v *View) Render(stdout, stderr io.Writer) int {
	switch v.vm.State {
	case StateSuccess:
		fmt.Fprintln(stdout, prettyJSON(v.vm.AST))
		return 0
	case StateGenerated:
		fmt.Fprint(stdout, v.vm.Source)
		return 0
	case StateBuilt:
		fmt.Fprintf(stderr, "built %s (via %s)\n", v.vm.OutPath, v.vm.Compiler)
		return 0
	case StateError:
		fmt.Fprintln(stderr, "error: "+v.message(v.vm.Err))
		if v.vm.Detail != "" {
			fmt.Fprintln(stderr, "  "+v.vm.Detail)
		}
		return 1
	default:
		return 0
	}
}

// prettyJSON indents the AST for display. The engine emits valid JSON, so
// on the unexpected chance indenting fails, fall back to the raw text.
func prettyJSON(s string) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(s), "", "  "); err != nil {
		return s
	}
	return buf.String()
}

// message maps an error enum to display text — owned by the view.
func (v *View) message(e ErrorKind) string {
	switch e {
	case ErrRead:
		return "could not read the source file"
	case ErrParse:
		return "could not parse the Python source"
	case ErrCompile:
		return "could not compile the Python source"
	case ErrBuild:
		return "could not build the executable"
	default:
		return "unknown error"
	}
}
