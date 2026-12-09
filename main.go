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
	atlasDados := sprites.CarregarAtlas("./recursos/sprite-atlas")
	//atlasDados.Print()
	game(atlasDados)

}

func game(atlasDados *sprites.AtlasDados) {
	rl.InitWindow(larguraTela, alturaTela, "carregador de atlas")
	rl.SetTargetFPS(60)
	atlasTextura := rl.LoadTexture("./recursos/" + atlasDados.Meta.Image)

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

	var frame sprites.Frame
	var tempoFrame float32
	var i int = 0

	rl.TraceLog(rl.LogInfo, "iniciando loop")
	//rl.SetTraceLogLevel(rl.LogError)

	frame = atlasDados.Frames[chavesParar[0]]

	var chave *[]string

	for !rl.WindowShouldClose() {

		chave = &chavesParar

		if estado == ANDAR {

			//tempoFrame = 0
			//i = 0
			chave = &chavesAndar
			if i > len(*chave) {
				i = 0
			}

		}

		fps := rl.GetFPS()
		dt := rl.GetFrameTime() //* float32(fps)
		tempoFrame += dt

		if tempoFrame > 0.1 {

			i = (i + 1) % len(*chave)

			kf := (*chave)[i]

			frame = atlasDados.Frames[kf]

			tempoFrame = 0

		}

		controles(dt * float32(fps))
		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		rl.DrawTexturePro(atlasTextura,
			rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //dest,
			rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: frame.Frame.W, Height: frame.Frame.H},         //dest
			rl.Vector2{X: frame.Frame.W * frame.Pivot.X, Y: frame.Frame.H * frame.Pivot.Y},                //origin
			rotacao,  //rotatior float
			rl.White, //tint
		)

		rl.DrawText(fmt.Sprintf("Rotacao %f  ", rotacao), 30, 30, 20, rl.White)
		rl.DrawText(fmt.Sprintf("FPS %d  ", fps), 30, 60, 20, rl.White)
		rl.EndDrawing()
	}
}
