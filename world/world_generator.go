package world

import (
	"fmt"
	"math"
	"time"

	"github.com/aquilax/go-perlin"
)

type WorldGenerator struct {
	seed   int64
	perlin *perlin.Perlin
}

func NewWorldGenerator(seed int64) *WorldGenerator {
	return &WorldGenerator{
		seed:   seed,
		perlin: perlin.NewPerlin(2, 2, 3, seed),
	}
}

func (g *WorldGenerator) LoadChunk(x, z int) *Chunk {

	start := time.Now()
	defer func() {
		fmt.Println("Chunk generation took", time.Since(start))
	}()

	pos_x := x
	pos_z := z

	var c Blocks
	for x := 0; x < CHUNK_SIZE; x++ {
		for z := 0; z < CHUNK_SIZE; z++ {
			worldX := float64(pos_x*CHUNK_SIZE + x)
			worldZ := float64(pos_z*CHUNK_SIZE + z)
			frequency := 0.1
			h_normilized := (g.perlin.Noise2D(float64(worldX)*frequency, float64(worldZ)*frequency) + 1) / 2
			h := 20 + h_normilized*20
			height := int(math.Floor(h))

			for y := 0; y < CHUNK_HEIGHT; y++ {
				if y > height {
					c[x][y][z] = AIR
				} else if y == height {
					c[x][y][z] = GRASS
				} else if y > height-4 {
					c[x][y][z] = DIRT
				} else {
					c[x][y][z] = STONE
				}
			}
		}
	}

	return NewChunk(c, pos_x, pos_z)
}
