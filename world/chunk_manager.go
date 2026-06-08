package world

import (
	"flender/wasm-webgl/math"
	"fmt"
	"sync"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

type chunkPos [2]int

const (
	WORKERS = 1
)

type ChunkManager struct {
	chunks         map[[2]int]*Chunk
	pendingChunks  map[[2]int]bool
	renderDistance int

	world_generator *WorldGenerator

	mu      sync.RWMutex
	work    chan chunkPos
	quit    chan struct{}
	wg      sync.WaitGroup
	workers int

	cache []*Chunk
}

func NewChunkManager(renderDistance int) *ChunkManager {
	cm := ChunkManager{
		chunks:          make(map[[2]int]*Chunk),
		pendingChunks:   make(map[[2]int]bool),
		renderDistance:  renderDistance,
		world_generator: NewWorldGenerator(10),
		work:            make(chan chunkPos, 100),
		quit:            make(chan struct{}),
		workers:         WORKERS,
		cache:           make([]*Chunk, 100),
	}
	for i := 0; i < WORKERS; i++ {
		cm.wg.Add(1)
		go cm.worker()
	}

	return &cm
}

func (cm *ChunkManager) worker() {
	defer cm.wg.Done()
	for {
		select {
		case pos := <-cm.work:
			chunk := cm.world_generator.LoadChunk(pos[0], pos[1])
			cm.mu.Lock()
			cm.chunks[pos] = chunk
			cm.mu.Unlock()

			// Release main thread cause there are no thread in wasm
			time.Sleep(time.Millisecond)
		case <-cm.quit:
			return
		}
	}
}

func (cm *ChunkManager) RequestChunk(x, z int) *Chunk {
	pos := chunkPos{x, z}
	chunk, ok := cm.chunks[pos]
	if ok {
		return chunk
	}

	if cm.pendingChunks[chunkPos{x, z}] {
		return nil
	}
	cm.pendingChunks[chunkPos{x, z}] = true

	select {
	case cm.work <- pos:
	default:
	}
	println(fmt.Sprintf("Chunk %d, %d not found", x, z))
	return nil
}

func (cm *ChunkManager) GetVisibleChunks(camera *math.Camera) []*Chunk {
	chunk_x := int(camera.Position[0] / CHUNK_SIZE)
	chunk_z := int(camera.Position[2] / CHUNK_SIZE)

	// visible := make([]*Chunk, 0, len(cm.chunks))
	cm.cache = cm.cache[:0]
	camDir := mgl32.Vec2{camera.Front.X(), camera.Front.Z()}.Normalize()

	cm.mu.RLock()
	for x := chunk_x - cm.renderDistance; x <= chunk_x+cm.renderDistance; x++ {
		for z := chunk_z - cm.renderDistance; z <= chunk_z+cm.renderDistance; z++ {

			chunkCenterX := float32(x)*CHUNK_SIZE + (CHUNK_SIZE / 2)
			chunkCenterZ := float32(z)*CHUNK_SIZE + (CHUNK_SIZE / 2)

			toChunk := mgl32.Vec2{
				chunkCenterX - camera.Position.X(),
				chunkCenterZ - camera.Position.Z(),
			}
			dist := toChunk.Len()

			if dist > CHUNK_SIZE {
				toChunk = toChunk.Normalize()
				dot := camDir.Dot(toChunk)
				if dot < 0.3 {
					continue
				}
			}

			if c := cm.RequestChunk(x, z); c != nil {
				// visible = append(visible, c)
				cm.cache = append(cm.cache, c)
			}

			// if chunk, exists := cm.chunks[pos]; exists {
			// 	visible = append(visible, chunk)
			// } else {
			// 	chunk := cm.world_generator.LoadChunk(x, z)
			// 	cm.chunks[pos] = chunk
			// 	visible = append(visible, chunk)
			// }
		}
	}

	cm.mu.RUnlock()
	return cm.cache
	// return visible
}

func (cm *ChunkManager) Close() {
	close(cm.quit)
	cm.wg.Wait()
}
