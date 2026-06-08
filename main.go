package main

import (
	_ "embed"
	"flender/wasm-webgl/core"
	"flender/wasm-webgl/core/plateform"
	"flender/wasm-webgl/math"
	"flender/wasm-webgl/world"
	"fmt"
	_ "image/png"
)

type Mouvement uint

const (
	FORWARD Mouvement = iota
	BACKWARD
	LEFT
	RIGHT
	UP
	DOWN
)

//go:embed assets/shaders/vertex.glsl
var vertex_shader string

//go:embed assets/shaders/fragment.glsl
var fragment_shader string

//go:embed assets/textures/terrain.png
var texture_bytes []byte

func main() {
	fmt.Println("🚀 Starting WebGL Application...")

	win, err := plateform.NewWindowWebGL()
	if err != nil {
		panic(err)
	}

	world := world.NewWorldWithSeed(10)
	width, height := win.GetResolution()
	camera := math.NewCameraWithResolution(0, 25, 30, 0, 0, float32(width), float32(height))

	// input.NewInputAdapter(input_manager, webapi.GetWindow().Window())

	shader, err := win.NewShader(vertex_shader, fragment_shader)
	if err != nil {
		panic(err)
	}

	renderer := win.Renderer(shader)

	// bytes, width, height, err := utils.DecodeImageToRGBA(texture_bytes)
	// if err != nil {
	// 	panic(err)
	// }

	texture := renderer.NewTextureFromBytes(texture_bytes)
	renderer.BindTexture(texture)

	game := core.NewGame(renderer, world, camera, win.GetInputManager())

	win.Run(func(dt float32) {
		game.Update(dt)
		game.Render()
	})

	select {}
}
