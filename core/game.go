package core

import (
	"flender/wasm-webgl/input"
	"flender/wasm-webgl/math"
	"flender/wasm-webgl/render"
	"flender/wasm-webgl/world"
)

type Game struct {
	renderer      *render.VoxelRenderer
	world         *world.World
	chunk_manager *world.ChunkManager
	camera        *math.Camera
	scene         *render.Scene
	input_manager *input.InputManager
	tick_rate     float32
	tick_acc      float32
	last_tick     float32
}

func NewGame(renderer *render.VoxelRenderer, world *world.World, camera *math.Camera, input_manager *input.InputManager) *Game {
	return &Game{
		renderer:      renderer,
		world:         world,
		chunk_manager: world.NewChunkManager(),
		camera:        camera,
		scene:         render.NewScene(),
		input_manager: input_manager,
		tick_rate:     1.0 / 20.0,
		tick_acc:      0.0,
		last_tick:     0.0,
	}
}

func (g *Game) tick(delta float32) {
	// g.renderer.BlockShader().SetVec3("lightPos", sunPos)
	g.world.Tick(delta)
}

func (g *Game) Update(delta float32) {

	// Mouvements
	if g.input_manager.IsActionPressed(input.MoveForward) {
		g.camera.MoveForward(delta)
	}
	if g.input_manager.IsActionPressed(input.MoveBackward) {
		g.camera.MoveBackward(delta)
	}
	if g.input_manager.IsActionPressed(input.MoveLeft) {
		g.camera.MoveLeft(delta)
	}
	if g.input_manager.IsActionPressed(input.MoveRight) {
		g.camera.MoveRight(delta)
	}
	if g.input_manager.IsActionPressed(input.MoveUp) {
		g.camera.MoveUp(delta)
	}
	if g.input_manager.IsActionPressed(input.MoveDown) {
		g.camera.MoveDown(delta)
	}

	dx, dy := g.input_manager.GetMouseDelta()
	if dx != 0 || dy != 0 {
		g.camera.Rotate(dx, dy)
	}

	g.tick_acc += delta
	for g.tick_acc >= g.tick_rate {
		g.tick(g.last_tick)
		g.tick_acc -= g.tick_rate
		g.last_tick = delta
	}
}

func (g *Game) Render() {
	g.scene.Chunks = g.scene.Chunks[:0]
	g.scene.Chunks = append(g.scene.Chunks, g.chunk_manager.GetVisibleChunks(g.camera)...)
	g.renderer.Render(g.scene, g.camera)
}
