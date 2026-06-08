package math

import (
	"flender/wasm-webgl/utils"
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	MAX_PITCH         = 80
	MOUSE_SENSITIVITY = 0.3
	MOUVEMENT_SPEED   = 7
)

var (
	WORLD_UP = mgl32.Vec3{0, 1, 0}
)

type Camera struct {
	Position mgl32.Vec3
	Yaw      float32
	Pitch    float32

	Front mgl32.Vec3
	Up    mgl32.Vec3
	Right mgl32.Vec3

	Fov    float32
	Aspect float32
	Near   float32
	Far    float32
}

func NewCamera(x, y, z, yaw, pitch float32) *Camera {
	return &Camera{
		Position: mgl32.Vec3{x, y, z},
		Yaw:      yaw,
		Pitch:    pitch,

		Front: mgl32.Vec3{0, 0, -1},
		Up:    mgl32.Vec3{0, 1, 0},
		Right: mgl32.Vec3{1, 0, 0},

		Fov:    60,
		Aspect: 600 / 600,
		Near:   0.1,
		Far:    1000,
	}
}

func NewCameraWithResolution(x, y, z, yaw, pitch, width, height float32) *Camera {
	return &Camera{
		Position: mgl32.Vec3{x, y, z},
		Yaw:      yaw,
		Pitch:    pitch,

		Front: mgl32.Vec3{0, 0, -1},
		Up:    mgl32.Vec3{0, 1, 0},
		Right: mgl32.Vec3{1, 0, 0},

		Fov:    60,
		Aspect: width / height,
		Near:   0.1,
		Far:    1000,
	}
}

func (c *Camera) Rotate(dx, dy float32) {

	dx *= MOUSE_SENSITIVITY
	dy *= MOUSE_SENSITIVITY

	c.Yaw += dx
	c.Pitch -= dy
	c.Pitch = utils.Clamp(c.Pitch, -MAX_PITCH, MAX_PITCH)

	c.updateCameraVectors()
}

func (c *Camera) updateCameraVectors() {
	yawRad := mgl32.DegToRad(c.Yaw)
	pitchRad := mgl32.DegToRad(c.Pitch)
	front := mgl32.Vec3{
		float32(math.Cos(float64(yawRad)) * math.Cos(float64(pitchRad))),
		float32(math.Sin(float64(pitchRad))),
		float32(math.Sin(float64(yawRad)) * math.Cos(float64(pitchRad))),
	}
	c.Front = front.Normalize()

	// Recalcule Right et Up
	c.Right = c.Front.Cross(WORLD_UP).Normalize()
	c.Up = c.Right.Cross(c.Front).Normalize()
}

func (c *Camera) GetViewMatrix() mgl32.Mat4 {
	return mgl32.LookAtV(c.Position, c.Position.Add(c.Front), c.Up)
}

func (c *Camera) GetProjectionMatrix() mgl32.Mat4 {
	return mgl32.Perspective(
		mgl32.DegToRad(c.Fov),
		c.Aspect,
		c.Near,
		c.Far,
	)
}

func (c *Camera) MoveForward(delta float32) {
	c.Position = c.Position.Add(mgl32.Vec3{c.Front.X(), 0, c.Front.Z()}.Normalize().Mul(delta * MOUVEMENT_SPEED))
}

func (c *Camera) MoveBackward(delta float32) {
	c.Position = c.Position.Sub(mgl32.Vec3{c.Front.X(), 0, c.Front.Z()}.Normalize().Mul(delta * MOUVEMENT_SPEED))
}

func (c *Camera) MoveRight(delta float32) {
	c.Position = c.Position.Add(c.Right.Mul(delta * MOUVEMENT_SPEED))
}

func (c *Camera) MoveLeft(delta float32) {
	c.Position = c.Position.Sub(c.Right.Mul(delta * MOUVEMENT_SPEED))
}

func (c *Camera) MoveUp(delta float32) {
	c.Position = c.Position.Add(mgl32.Vec3{0, 1, 0}.Mul(delta * MOUVEMENT_SPEED))
}

func (c *Camera) MoveDown(delta float32) {
	c.Position = c.Position.Sub(mgl32.Vec3{0, 1, 0}.Mul(delta * MOUVEMENT_SPEED))
}
