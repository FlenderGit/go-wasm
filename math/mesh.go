package math

import (
	"flender/wasm-webgl/utils"

	"github.com/gowebapi/webapi/graphics/webgl"
	"github.com/gowebapi/webapi/graphics/webgl2"
)

type Mesh struct {
	vao         *webgl2.VertexArrayObject
	vbo, ebo    *webgl.Buffer
	vertexCount int
	indexCount  int

	vertices []float32
	indices  []uint32

	isInitialized bool
}

func NewMesh(vertices []Vertex, indices []uint32) *Mesh {

	// vertices: []Vertex -> []float32
	var verticesFloat32 []float32
	for _, v := range vertices {
		verticesFloat32 = append(verticesFloat32, v.Position[:]...)
		verticesFloat32 = append(verticesFloat32, v.Uv[:]...)
		verticesFloat32 = append(verticesFloat32, v.Normal[:]...)
	}

	return &Mesh{
		vertexCount:   len(vertices),
		indexCount:    len(indices),
		isInitialized: false,
		vertices:      verticesFloat32,
		indices:       indices,
	}
}

func (m *Mesh) IndexCount() int {
	return m.indexCount
}

func (m *Mesh) VertexCount() int {
	return m.vertexCount
}

func (m *Mesh) IsInitialized() bool {
	return m.isInitialized
}

func (m *Mesh) Init(gl *webgl2.RenderingContext) {

	m.vao = gl.CreateVertexArray()
	gl.BindVertexArray(m.vao)

	m.vbo = gl.CreateBuffer()
	gl.BindBuffer(webgl2.ARRAY_BUFFER, m.vbo)
	vertices_float32 := utils.ArrayToFloat32Array(m.vertices)
	gl.BufferData(webgl.ARRAY_BUFFER, len(m.vertices)*4, webgl.STATIC_DRAW)
	gl.BufferSubData(webgl.ARRAY_BUFFER, 0, vertices_float32)

	gl.VertexAttribPointer(0, 3, webgl.FLOAT, false, 32, 0)
	gl.EnableVertexAttribArray(0)

	gl.VertexAttribPointer(1, 2, webgl.FLOAT, false, 32, 12)
	gl.EnableVertexAttribArray(1)

	gl.VertexAttribPointer(2, 3, webgl.FLOAT, false, 32, 20)
	gl.EnableVertexAttribArray(2)

	m.ebo = gl.CreateBuffer()
	gl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, m.ebo)
	gl.BufferData(webgl.ELEMENT_ARRAY_BUFFER, len(m.indices)*4, webgl.STATIC_DRAW)
	indexes := utils.ArrayToUint32Array(m.indices)
	gl.BufferSubData(webgl.ELEMENT_ARRAY_BUFFER, 0, indexes)

	// Unbind VAO and set as initialized
	// gl.BindVertexArray(nil)
	m.isInitialized = true
}

func (m *Mesh) Render(gl *webgl2.RenderingContext) {
	if m.isInitialized == false {
		return
	}

	gl.BindVertexArray(m.vao)
	gl.DrawElements(webgl.TRIANGLES, m.indexCount, webgl.UNSIGNED_INT, 0)
}
