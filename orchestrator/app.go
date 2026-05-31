// Package orchestrator is the assembly diagram of the system: the only
// place that imports concrete types from every layer and wires them.
package orchestrator

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"os"

	"pythoncompiler/domain"
	"pythoncompiler/infra/capyengine"
	"pythoncompiler/infra/ccompiler"
	"pythoncompiler/infra/filesource"
	"pythoncompiler/infra/runner"
	"pythoncompiler/io/cli"
	orchfeatures "pythoncompiler/orchestrator/features"
	orchusecases "pythoncompiler/orchestrator/usecases"
)

// App is the top-level entry point. It builds the object graph once and
// drives a single parse-and-render pass.
type App struct {
	view   *cli.View
	vm     *cli.ViewModel
	bundle *orchusecases.BundleImpl
}

// Mode selects what Run produces from the source file.
type Mode int

const (
	ModeParse   Mode = iota // emit the JSON AST
	ModeCompile             // emit generated target-language source
	ModeBuild               // transpile and link a native executable
	ModeRun                 // transpile, link to a temp binary, and run it
)

// New constructs the full wired-up application.
func New() (*App, error) {
	engine, err := capyengine.New()
	if err != nil {
		return nil, err
	}
	parser := orchfeatures.MakeParser(engine)
	parseUC := orchusecases.MakeParsePython(parser.Parse)
	compileUC := orchusecases.MakeCompile(parser.Parse, orchfeatures.MakeCBackend())
	buildUC := orchusecases.MakeBuild(compileUC.Execute, compileUC.ExecuteProgram, ccompiler.Compile)
	vm := cli.NewViewModel(parseUC, compileUC, buildUC)
	bundle := orchusecases.MakeBundle(func(path string) (string, bool) {
		code, err := filesource.Read(path)
		return code, err == nil
	})
	return &App{view: cli.NewView(vm), vm: vm, bundle: bundle}, nil
}

// Run processes the Python program at path per mode and renders the result.
// Build mode follows the entry file's local import graph, lowers the whole
// program to C, and links a native executable at out (an empty out is derived
// from the entry file name). Compile mode does the same lowering but emits the
// C source instead of linking; parse mode emits the AST of just the one file.
// It returns the process exit code.
func (a *App) Run(mode Mode, path, out string, stdout, stderr io.Writer) int {
	switch mode {
	case ModeRun:
		prog, err := a.bundle.Modules(path)
		if err != nil {
			a.vm.OnReadError()
			return a.view.Render(stdout, stderr)
		}
		// Build to a throwaway location, then execute it. The "built …"
		// notice is suppressed in run mode: the user wants the program's
		// own output, which streams straight to stdout/stderr below.
		dir, err := os.MkdirTemp("", "py2run")
		if err != nil {
			a.vm.OnReadError()
			return a.view.Render(stdout, stderr)
		}
		defer os.RemoveAll(dir)
		bin := filepath.Join(dir, "program")
		if len(prog.Modules) == 1 {
			m := prog.Modules[0]
			a.vm.OnBuild(domain.Source{Path: m.Path, Code: m.Code}, bin)
		} else {
			a.vm.OnBuildProgram(prog, bin)
		}
		if a.vm.State == cli.StateError {
			return a.view.Render(stdout, stderr)
		}
		code, runErr := runner.Run(bin, stdout, stderr)
		if runErr != nil {
			fmt.Fprintln(stderr, "error: could not run the built executable")
			fmt.Fprintln(stderr, "  "+runErr.Error())
			return 1
		}
		return code
	case ModeBuild:
		prog, err := a.bundle.Modules(path)
		if err != nil {
			a.vm.OnReadError()
			return a.view.Render(stdout, stderr)
		}
		if out == "" {
			out = defaultOutPath(path)
		}
		if len(prog.Modules) == 1 {
			m := prog.Modules[0]
			a.vm.OnBuild(domain.Source{Path: m.Path, Code: m.Code}, out)
		} else {
			a.vm.OnBuildProgram(prog, out)
		}
	case ModeCompile:
		prog, err := a.bundle.Modules(path)
		if err != nil {
			a.vm.OnReadError()
			return a.view.Render(stdout, stderr)
		}
		// A program with no local imports is a single module: keep the
		// legacy single-file path (flat lowering, `main` → C `int main`).
		// Two or more modules use the program path: each module keeps its
		// own namespace and is linked by a run-once init function.
		if len(prog.Modules) == 1 {
			m := prog.Modules[0]
			a.vm.OnCompile(domain.Source{Path: m.Path, Code: m.Code})
		} else {
			a.vm.OnCompileProgram(prog)
		}
	default:
		code, err := filesource.Read(path)
		if err != nil {
			a.vm.OnReadError()
			return a.view.Render(stdout, stderr)
		}
		a.vm.OnParse(domain.Source{Path: path, Code: code})
	}
	return a.view.Render(stdout, stderr)
}

// defaultOutPath derives an executable name from the entry source path by
// dropping its directory and .py extension, placing the binary in the
// current working directory (e.g. demos/foo/main.py → ./main).
func defaultOutPath(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// Usage prints CLI usage to w.
func Usage(w io.Writer) {
	fmt.Fprintln(w, "usage: py2 [build | run | compile | parse] <file.py> [-o out]")
	fmt.Fprintln(w, "  build (default)   transpile the program (following imports) and link a native executable")
	fmt.Fprintln(w, "  run               transpile, link to a temp binary, and run it (forwards its exit code)")
	fmt.Fprintln(w, "  compile, --emit-c emit the generated C source to stdout")
	fmt.Fprintln(w, "  parse             emit the JSON AST of a single file")
	fmt.Fprintln(w, "  -o out            output path for the built executable (build mode)")
}
