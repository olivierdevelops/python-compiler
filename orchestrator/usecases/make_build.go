package orchusecases

import (
	"pythoncompiler/domain"
	"pythoncompiler/usecases/build"
)

// BuildImpl satisfies build.Build (and the io-side cli.BuildUseCase of the
// same shape). It chains the two capabilities it was given: transpile the
// Python program to target-language source, then link that source into a
// native executable.
type BuildImpl struct {
	generate        build.GenerateFn
	generateProgram build.GenerateProgramFn
	link            build.LinkFn
}

// MakeBuild wires the transpile capabilities (the compile use case) and the
// link capability (the C toolchain adapter) into the build use case.
func MakeBuild(generate build.GenerateFn, generateProgram build.GenerateProgramFn, link build.LinkFn) *BuildImpl {
	return &BuildImpl{generate: generate, generateProgram: generateProgram, link: link}
}

func (b *BuildImpl) Execute(src domain.Source, out string) (domain.Built, error) {
	gen, err := b.generate(src)
	if err != nil {
		return domain.Built{}, err
	}
	return b.linkSource(gen.Source, out)
}

func (b *BuildImpl) ExecuteProgram(prog domain.Program, out string) (domain.Built, error) {
	gen, err := b.generateProgram(prog)
	if err != nil {
		return domain.Built{}, err
	}
	return b.linkSource(gen.Source, out)
}

func (b *BuildImpl) linkSource(source, out string) (domain.Built, error) {
	compiler, err := b.link(source, out)
	if err != nil {
		return domain.Built{}, err
	}
	return domain.Built{OutPath: out, Compiler: compiler}, nil
}
