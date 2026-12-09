package main

import (
	"fmt"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-carregar-atlas/sprites"
)

var larguraTela int32 = 1024
var alturaTela int32 = 768
var rotacao float32 = 0
var posicao rl.Vector2 = rl.Vector2{X: 100, Y: 100}

func main() {
	var atlasDados sprites.AtlasDados
	atlasDados.CarregarAtlas("./recursos/sprite-atlas.json")
	//atlasDados.Print()
	game(&atlasDados)

}

func game(atlasDados *sprites.AtlasDados) {
	rl.InitWindow(larguraTela, alturaTela, "carregador de atlas")
	rl.SetTargetFPS(60)
	atlasTextura := rl.LoadTexture("./recursos/" + atlasDados.Meta.Image)

	atlasDados.Textura = &atlasTextura

	chavesAndar := make([]string, 0, len(atlasDados.Frames))
	chavesAndar = chavesAndar[:0]

	rl.TraceLog(rl.LogInfo, "Carregar Chaves")

	for i := 0; ; i++ {
		key := "rato/andar/" + strconv.Itoa(i)
		_, ok := atlasDados.Frames[key]

		if !ok {
			break
		}
		rl.TraceLog(rl.LogInfo, "%s", key)
		chavesAndar = append(chavesAndar, key)

	}

	chavesParar := make([]string, 0, len(atlasDados.Frames))
	chavesParar = chavesParar[:0]

	rl.TraceLog(rl.LogInfo, "Carregar Chaves")
	for i := 0; ; i++ {
		key := "rato/parado/" + strconv.Itoa(i)
		_, ok := atlasDados.Frames[key]

		if !ok {
			break
		}
		rl.TraceLog(rl.LogInfo, "%s", key)
		chavesParar = append(chavesParar, key)

	}

	var tempoFrame float32
	var i int = 0

	rl.TraceLog(rl.LogInfo, "iniciando loop")

	var chavesSelecionada *[]string
	var chave string = chavesParar[0]
	var fps float32
	var dt float32
	for !rl.WindowShouldClose() {

		fps = float32(rl.GetFPS())
		dt = rl.GetFrameTime()
		tempoFrame += dt

		chavesSelecionada = &chavesParar

		if estado == ANDAR {
			chavesSelecionada = &chavesAndar
		}

		if tempoFrame > 0.1 {
			i = (i + 1) % len(*chavesSelecionada)
			chave = (*chavesSelecionada)[i]
			tempoFrame = 0
		}

		controles(dt * float32(fps))

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		atlasDados.DesenharSprite(
			posicao,
			rotacao,
			chave,
		)

		rl.DrawText(fmt.Sprintf("Rotacao %f  ", rotacao), 30, 30, 20, rl.White)
		rl.DrawText(fmt.Sprintf("FPS %f  ", fps), 30, 60, 20, rl.White)
		rl.EndDrawing()
	}
}
