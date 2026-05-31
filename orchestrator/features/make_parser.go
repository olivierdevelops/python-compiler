// Package orchfeatures builds wired-up feature structs from infra adapters.
package orchfeatures

import (
	"pythoncompiler/features"
	"pythoncompiler/infra/capyengine"
)

// MakeParser builds the Parser capability, plugging the Capy engine in as
// the implementation of Parse.
func MakeParser(engine *capyengine.Engine) features.Parser {
	return features.Parser{
		Parse: func(code string) (string, error) {
			return engine.Transpile(code)
		},
	}
}
