package sprites

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func CarregarAtlas(atlasPath string) *AtlasDados {
	atlasPath = "./recursos/sprite-atlas"

	jsonBytes, err := os.ReadFile(atlasPath + ".json")
	if err != nil {
		log.Printf("error %s", err.Error())
	}
	//defer close(jsonBytes)

	atlasStruct := AtlasDados{}
	err = json.Unmarshal(jsonBytes, &atlasStruct)
	if err != nil {
		log.Printf("error %s", err.Error())
	}

	return &atlasStruct
}

func (a *AtlasDados) Print() {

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
