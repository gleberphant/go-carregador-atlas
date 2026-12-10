package atlas

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func (a *AtlaData) CarregarAtlas(atlasPath string) {

	jsonBytes, err := os.ReadFile(atlasPath)
	if err != nil {
		log.Printf("error %s", err.Error())
	}

	err = json.Unmarshal(jsonBytes, a)
	if err != nil {
		log.Printf("error %s", err.Error())
	}

}

func (a *AtlaData) Print() {

	for nome, frames := range a.Frames {

		fmt.Printf(
			"\n nome | %s Frame: %f ",
			nome,
			frames.Frame,
			//frames.SpriteSourceSize,
		)
	}

	fmt.Printf(
		"\n App %s \n Imagem: %s \n ",
		a.Meta.App,
		a.Meta.Image,
	)

}
