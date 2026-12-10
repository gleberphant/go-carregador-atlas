package atlas

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func (a *PackageData) LoadAtlas(atlasPath string) {

	jsonBytes, err := os.ReadFile(atlasPath)
	if err != nil {
		log.Printf("error %s", err.Error())
	}

	err = json.Unmarshal(jsonBytes, a)
	if err != nil {
		log.Printf("error %s", err.Error())
	}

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
