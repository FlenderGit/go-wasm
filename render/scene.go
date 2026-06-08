package render

import "flender/wasm-webgl/world"

const (
	CHUNK_BUFFER_SIZE = 64
)

type Scene struct {
	Chunks []*world.Chunk
}

func NewScene() *Scene {
	return &Scene{
		Chunks: make([]*world.Chunk, CHUNK_BUFFER_SIZE),
	}
}
