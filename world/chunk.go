package world

import (
	"flender/wasm-webgl/math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/gowebapi/webapi/graphics/webgl"
)

const (
	CHUNK_SIZE   = 16
	CHUNK_HEIGHT = 256

	TILE_SIZE  = 16.0
	ATLAS_SIZE = 256.0
)

type VoxelType uint8
type Blocks [CHUNK_SIZE][CHUNK_HEIGHT][CHUNK_SIZE]VoxelType

const (
	AIR VoxelType = iota
	STONE
	DIRT
	GRASS
	WOOD
)

type FaceDir int

const (
	FaceUp FaceDir = iota
	FaceDown
	FaceEast  // +X
	FaceWest  // -X
	FaceNorth // +Z
	FaceSouth // -Z
)

type Chunk struct {
	Blocks Blocks
	mesh   *math.Mesh
	x, y   int
}

func NewChunk(blocks Blocks, x, y int) *Chunk {

	chunk := &Chunk{
		Blocks: blocks,
		x:      x,
		y:      y,
	}

	// gl.GenVertexArrays(1, &chunk.vao)
	// gl.GenBuffers(1, &chunk.vbo)
	// gl.GenBuffers(1, &chunk.ebo)

	return chunk
}

func (chunk *Chunk) ViewModel() *mgl32.Mat4 {
	model := mgl32.Ident4()
	model = model.Mul4(mgl32.Translate3D(float32(chunk.x)*CHUNK_SIZE, 0, float32(chunk.y)*CHUNK_SIZE))
	return &model
}

func (chunk *Chunk) GetBlock(x, y, z int) VoxelType {
	if x < 0 || y < 0 || z < 0 || x >= CHUNK_SIZE || y >= CHUNK_HEIGHT || z >= CHUNK_SIZE {
		return AIR
	}
	return chunk.Blocks[x][y][z]
}

func (chunk *Chunk) Mesh() *math.Mesh {
	if chunk.mesh != nil {
		return chunk.mesh
	}

	vertices := make([]math.Vertex, 0, CHUNK_SIZE*CHUNK_SIZE*CHUNK_HEIGHT/2)
	indices := make([]uint32, 0, len(vertices)*6/4)

	for x := range CHUNK_SIZE {
		for y := range CHUNK_HEIGHT {
			for z := range CHUNK_SIZE {

				blockType := chunk.Blocks[x][y][z]
				if blockType == AIR {
					continue
				}

				pos := [3]int{x, y, z}

				// FaceUp
				if y == CHUNK_HEIGHT-1 || chunk.Blocks[x][y+1][z] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceUp)
					addFace(&vertices, &indices, pos, FaceUp, getTileUV(tx, ty))
				}
				// FaceDown
				if y == 0 || chunk.Blocks[x][y-1][z] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceDown)
					addFace(&vertices, &indices, pos, FaceDown, getTileUV(tx, ty))
				}
				// FaceEast
				if x == CHUNK_SIZE-1 || chunk.Blocks[x+1][y][z] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceEast)
					addFace(&vertices, &indices, pos, FaceEast, getTileUV(tx, ty))
				}
				// FaceWest
				if x == 0 || chunk.Blocks[x-1][y][z] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceWest)
					addFace(&vertices, &indices, pos, FaceWest, getTileUV(tx, ty))
				}
				// FaceNorth
				if z == CHUNK_SIZE-1 || chunk.Blocks[x][y][z+1] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceNorth)
					addFace(&vertices, &indices, pos, FaceNorth, getTileUV(tx, ty))
				}
				// FaceSouth
				if z == 0 || chunk.Blocks[x][y][z-1] == AIR {
					tx, ty := getTileUVCoordinates(blockType, FaceSouth)
					addFace(&vertices, &indices, pos, FaceSouth, getTileUV(tx, ty))
				}

			}
		}
	}

	chunk.mesh = math.NewMesh(vertices, indices)

	// println("Chunk mesh generated")
	return chunk.mesh

}

func addFace(vertices *[]math.Vertex, indices *[]uint32, pos [3]int, dir FaceDir, uvs [4]*mgl32.Vec2) {
	x, y, z := float32(pos[0]), float32(pos[1]), float32(pos[2])
	var corners [4]*mgl32.Vec3
	var normal *mgl32.Vec3

	switch dir {
	case FaceUp: // Y+ (regarde vers le haut)
		corners = [4]*mgl32.Vec3{
			{x, y + 1, z},         // 0
			{x + 1, y + 1, z},     // 1
			{x + 1, y + 1, z + 1}, // 2
			{x, y + 1, z + 1},     // 3
		}
		normal = &mgl32.Vec3{0, 1, 0}

	case FaceDown: // Y- (regarde vers le bas)
		corners = [4]*mgl32.Vec3{
			{x, y, z + 1},     // 0 (inversé pour bon winding)
			{x + 1, y, z + 1}, // 1
			{x + 1, y, z},     // 2
			{x, y, z},         // 3
		}
		normal = &mgl32.Vec3{0, -1, 0}

	case FaceEast: // X+ (regarde vers la droite)
		corners = [4]*mgl32.Vec3{
			{x + 1, y, z},         // 0
			{x + 1, y, z + 1},     // 1
			{x + 1, y + 1, z + 1}, // 2
			{x + 1, y + 1, z},     // 3
		}
		normal = &mgl32.Vec3{1, 0, 0}

	case FaceWest: // X- (regarde vers la gauche)
		corners = [4]*mgl32.Vec3{
			{x, y, z + 1},     // 0 (inversé)
			{x, y, z},         // 1
			{x, y + 1, z},     // 2
			{x, y + 1, z + 1}, // 3
		}
		normal = &mgl32.Vec3{-1, 0, 0}

	case FaceNorth: // Z+ (regarde vers l'avant)
		corners = [4]*mgl32.Vec3{
			{x + 1, y, z + 1},     // 0 (inversé)
			{x, y, z + 1},         // 1
			{x, y + 1, z + 1},     // 2
			{x + 1, y + 1, z + 1}, // 3
		}
		normal = &mgl32.Vec3{0, 0, 1}

	case FaceSouth: // Z- (regarde vers l'arrière)
		corners = [4]*mgl32.Vec3{
			{x, y, z},         // 0
			{x + 1, y, z},     // 1
			{x + 1, y + 1, z}, // 2
			{x, y + 1, z},     // 3
		}
		normal = &mgl32.Vec3{0, 0, -1}
	}

	baseIndex := uint32(len(*vertices))
	for i := 0; i < 4; i++ {
		*vertices = append(*vertices, math.Vertex{
			Position: corners[i],
			Uv:       uvs[i],
			Normal:   normal, // La même normale pour tous les sommets d'une face
		})
	}

	*indices = append(*indices,
		baseIndex, baseIndex+1, baseIndex+2,
		baseIndex, baseIndex+2, baseIndex+3,
	)
}

func getTileUVCoordinates(voxel_type VoxelType, direction FaceDir) (x, y uint32) {
	switch voxel_type {
	case GRASS:
		switch direction {
		case FaceUp:
			return 0, 0
		case FaceDown:
			return 2, 0
		default:
			return 3, 0
		}
	case DIRT:
		return 2, 0
	case STONE:
		return 1, 0
	default:
		return 1, 1
	}

}

func getTileUV(x, y uint32) [4]*mgl32.Vec2 {
	// Calcul des coordonnées UV normalisées [0..1]
	u := float32(x) * TILE_SIZE / ATLAS_SIZE
	v := float32(y) * TILE_SIZE / ATLAS_SIZE
	size := float32(TILE_SIZE / ATLAS_SIZE)

	// Padding pour éviter le bleeding
	padding := float32(0.5 / ATLAS_SIZE)

	return [4]*mgl32.Vec2{
		{u + padding, v + size - padding},        // 0: haut-gauche (flip V)
		{u + size - padding, v + size - padding}, // 1: haut-droite (flip V)
		{u + size - padding, v + padding},        // 2: bas-droite (flip V)
		{u + padding, v + padding},               // 3: bas-gauche (flip V)
	}
}

func (chunk *Chunk) Clean(gl *webgl.RenderingContext) {
	// Deleate buffer
	// gl.DeleteVertexArrays(1, &c.VAO)
	// gl.DeleteBuffers(1, &c.VBO)
	// gl.DeleteBuffers(1, &c.EBO)
}
