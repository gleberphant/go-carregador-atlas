package main

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	PARAR int = iota
	ANDAR
)

var estado int = PARAR

func controles(dt float32) {
	estado = PARAR

	if rl.IsKeyDown(rl.KeyQ) {
		rotacao -= 1 * dt

	}

	if rl.IsKeyDown(rl.KeyE) {
		rotacao += 1 * dt

	}

	if rl.IsKeyDown(rl.KeyA) {
		posicao.X -= 5 * dt
		rotacao = -90
		estado = ANDAR
	}

	if rl.IsKeyDown(rl.KeyD) {
		posicao.X += 5 * dt
		rotacao = 90
		estado = ANDAR
	}
	if rl.IsKeyDown(rl.KeyS) {
		posicao.Y += 5 * dt
		rotacao = 180
		estado = ANDAR
	}

	if rl.IsKeyDown(rl.KeyW) {
		posicao.Y -= 5 * dt
		rotacao = 0
		estado = ANDAR

	}
}
