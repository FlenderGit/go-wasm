package world

import (
	m "flender/wasm-webgl/math"

	"github.com/aquilax/go-perlin"
)

type World struct {
	p      *perlin.Perlin
	chunks [WORLD_SIZE][WORLD_SIZE]*Chunk
}

const (
	ALPHA = 2
	BETA  = 2
	N     = 3

	WORLD_SIZE = 16
)

func NewWorld() *World {
	seed := randomSeed()
	return &World{
		p: perlin.NewPerlin(ALPHA, BETA, N, seed),
	}
}

func NewWorldWithSeed(seed int64) *World {
	return &World{
		p: perlin.NewPerlin(ALPHA, BETA, N, seed),
	}
}

func (w *World) NewChunkManager() *ChunkManager {
	return NewChunkManager(4)
}

func (w *World) Tick(delta float32) {}

func (w *World) GetChunk(x, y int) *Chunk {
	return w.chunks[x][y]
}

func (w *World) GetBlock(x, y, z int) VoxelType {
	chunkX := x / CHUNK_SIZE
	chunkY := z / CHUNK_SIZE
	chunk := w.GetChunk(chunkX, chunkY)
	if chunk == nil {
		return AIR
	}
	return chunk.GetBlock(x%CHUNK_SIZE, y, z%CHUNK_SIZE)
}

func (w *World) VisibleChunks(camera *m.Camera) []*Chunk {
	chunks := make([]*Chunk, 0)

	for x := 0; x < WORLD_SIZE; x++ {
		for y := 0; y < WORLD_SIZE; y++ {
			chunk := w.GetChunk(x, y)
			if chunk != nil {
				chunks = append(chunks, chunk)
			}
		}
	}

	return chunks
}

func (w *World) GetTargetedBlock(cam *m.Camera) (pos [3]int, found bool) {
	maxDist := 5.0
	posCam := cam.Position
	dir := cam.Front

	// Parcourt la grille en pas de 0.1 bloc
	for t := 0.0; t < maxDist; t += 0.1 {
		tt := float32(t)
		x := int(posCam[0] + dir[0]*tt)
		y := int(posCam[1] + dir[1]*tt)
		z := int(posCam[2] + dir[2]*tt)

		if block := w.GetBlock(x, y, z); block != AIR {
			return [3]int{x, y, z}, true
		}
	}
	return [3]int{}, false
}

func randomSeed() int64 {
	return 100
}
