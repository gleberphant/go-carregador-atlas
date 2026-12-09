package main

import rl "github.com/gen2brain/raylib-go/raylib"

var larguraTela = 1024
var alturaTela = 768

func main() {

	rl.InitWindow(larguraTela, alturaTela, "carregador de atlas")

	for !rl.WindowShouldClose() {

		rl.BeginDrawing

		rl.ClearBackground(rl.Black)
		rl.DrawText("Exemplo carregador de atlas", 400, alturaTela, 10, rl.White)
		rl.EndDrawing
	}
}
