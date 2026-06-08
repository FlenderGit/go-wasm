package math

import "github.com/go-gl/mathgl/mgl32"

type Vertex struct {
	Position *mgl32.Vec3
	Uv       *mgl32.Vec2
	Normal   *mgl32.Vec3
}
