package render

import (
	m "flender/wasm-webgl/math"
	"flender/wasm-webgl/utils"
	"flender/wasm-webgl/world"

	"github.com/gowebapi/webapi/graphics/webgl"
	"github.com/gowebapi/webapi/graphics/webgl2"
)

type VoxelRenderer struct {
	gl           *webgl2.RenderingContext
	block_shader *Shader

	sunAngle float64
}

func (r *VoxelRenderer) BlockShader() *Shader {
	return r.block_shader
}

func NewRenderer(gl *webgl2.RenderingContext, shader *Shader) *VoxelRenderer {

	gl.ClearColor(0.2, 0.2, 0.2, 1.0)
	gl.Enable(webgl.DEPTH_TEST)

	gl.Enable(webgl.CULL_FACE)
	gl.CullFace(webgl.BACK)
	gl.FrontFace(webgl.CW)

	return &VoxelRenderer{
		gl:           gl,
		block_shader: shader,

		sunAngle: 0.0,
	}
}

func (r *VoxelRenderer) NewTextureFromBytes(data []byte) *webgl.Texture {
	data, w, h, err := utils.DecodeImageToRGBA(data)
	if err != nil {
		panic(err)
	}
	return NewTextureFromBytes(r.gl, data, w, h)
}

func (r *VoxelRenderer) BindTexture(texture *webgl.Texture) {
	r.gl.ActiveTexture(webgl.TEXTURE0)
	r.gl.BindTexture(webgl.TEXTURE_2D, texture)
}

func (r *VoxelRenderer) RenderChunks(chunks []*world.Chunk, camera *m.Camera) {
	r.block_shader.Use()

	// Bind uniform
	view := camera.GetViewMatrix()
	projection := camera.GetProjectionMatrix()

	r.block_shader.SetMat4("view", view)
	r.block_shader.SetMat4("projection", projection)

	for _, chunk := range chunks {
		mesh := chunk.Mesh()
		if mesh.IsInitialized() == false {
			mesh.Init(r.gl)
		}

		model := chunk.ViewModel()
		r.block_shader.SetMat4("model", *model)

		mesh.Render(r.gl)
	}
}

func (r *VoxelRenderer) Render(scene *Scene, camera *m.Camera) {

	r.gl.Clear(webgl.COLOR_BUFFER_BIT | webgl.DEPTH_BUFFER_BIT)

	r.RenderChunks(scene.Chunks, camera)
}

// r.shader.Use()

// // Sun
// sunPos := []float32{
// 	float32(math.Cos(r.sunAngle) * 100),
// 	float32(math.Sin(r.sunAngle) * 100),
// 	0,
// }

// r.shader.SetVec3("lightPos", sunPos)
// r.sunAngle += 0.001

// if target, found := world.GetTargetedBlock(camera); found {
// 	if false {
// 		println(target)
// 	}
// }

// for _, chunk := range world.VisibleChunks(camera) {
// 	mesh := chunk.Mesh()
// 	if mesh.VertexCount() == 0 {
// 		continue
// 	}

// 	if !mesh.IsInitialized() {
// 		mesh.Init(r.gl)
// 	}

// 	r.gl.BindBuffer(webgl.ARRAY_BUFFER, mesh.VertexBuffer())

// 	model := chunk.ViewModel()
// 	r.shader.SetMat4("model", *model)

// 	// old: stride 32

// 	r.gl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, mesh.IndexBuffer())

// 	r.gl.DrawElements(
// 		webgl.TRIANGLES,
// 		mesh.IndexCount(),
// 		webgl.UNSIGNED_INT,
// 		0,
// 	)

// Display clear

// r.gl.BindVertexArray(nil)
// r.gl.BindBuffer(webgl.ARRAY_BUFFER, nil)
// r.gl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, nil)
