package gocarregaratlas

import (
	"encoding/json"
	"fmt"
	"os"
)

func (a *PackageData) LoadAtlas(atlasPath string) error {
	jsonBytes, err := os.ReadFile(atlasPath)
	if err != nil {
		return fmt.Errorf("erro ao ler arquivo do atlas %q: %w", atlasPath, err)
	}

	if err := json.Unmarshal(jsonBytes, a); err != nil {
		return fmt.Errorf("erro ao decodificar JSON do atlas %q: %w", atlasPath, err)
	}

	return nil
}

func (a *PackageData) PrintFrames() {

	for nome, frames := range a.Frames {

		fmt.Printf(
			"\n Key %s | Frame Data: %f ",
			nome,
			frames.Frame,
		)
	}

	fmt.Printf(
		"\n App %s \n Imagem: %s \n ",
		a.Meta.App,
		a.Meta.Image,
	)

}
