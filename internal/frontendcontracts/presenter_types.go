package frontendcontracts

import (
	"fmt"

	"github.com/coder/guts"
	gutsconfig "github.com/coder/guts/config"
)

func RenderPresenterTypes(packagePath string) ([]byte, error) {
	parser, err := guts.NewGolangParser()
	if err != nil {
		return nil, err
	}
	parser.IncludeCustomDeclaration(gutsconfig.StandardMappings())
	if err := parser.IncludeGenerate(packagePath); err != nil {
		return nil, err
	}
	// guts logs package diagnostics instead of returning them.
	pkg := parser.Pkgs[packagePath]
	if pkg == nil || pkg.IllTyped {
		return nil, fmt.Errorf("could not load %s as a Go package", packagePath)
	}

	declarations, err := parser.ToTypescript()
	if err != nil {
		return nil, err
	}
	declarations.ApplyMutations(gutsconfig.ExportTypes, gutsconfig.EnumAsTypes)

	source, err := declarations.Serialize()
	return []byte(source), err
}
