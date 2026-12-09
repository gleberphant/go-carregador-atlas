package sprites

import rl "github.com/gen2brain/raylib-go/raylib"

func DesenharSprite(posicao rl.Vector2, rotacao float32, chave string, atlas *AtlasDados) {

	frame := atlas.Frames[chave]

	rl.DrawTexturePro(*atlas.Textura,
		rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //dest,
		rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: frame.Frame.W, Height: frame.Frame.H},         //dest
		rl.Vector2{X: frame.Frame.W * frame.Pivot.X, Y: frame.Frame.H * frame.Pivot.Y},                //origin
		rotacao,  //rotatior float
		rl.White, //tint
	)

}
