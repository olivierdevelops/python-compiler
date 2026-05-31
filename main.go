package main

import (
	"fmt"
	"os"

	"pythoncompiler/orchestrator"
)

func main() {
	mode := orchestrator.ModeBuild
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "build":
			mode = orchestrator.ModeBuild
			args = args[1:]
		case "run":
			mode = orchestrator.ModeRun
			args = args[1:]
		case "--emit-c", "compile":
			mode = orchestrator.ModeCompile
			args = args[1:]
		case "parse":
			mode = orchestrator.ModeParse
			args = args[1:]
		}
	}

	// -o <out> selects the build output path; it is only meaningful in
	// build mode and may appear before or after the source file.
	var out string
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			out = args[i+1]
			i++
			continue
		}
		rest = append(rest, args[i])
	}

	if len(rest) != 1 {
		orchestrator.Usage(os.Stderr)
		os.Exit(2)
	}
	app, err := orchestrator.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: "+err.Error())
		os.Exit(1)
	}
	os.Exit(app.Run(mode, rest[0], out, os.Stdout, os.Stderr))
}
