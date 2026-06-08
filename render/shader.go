package render

import (
	"flender/wasm-webgl/utils"
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/gowebapi/webapi/graphics/webgl"
	"github.com/gowebapi/webapi/graphics/webgl2"
)

type Shader struct {
	id *webgl.Program
	gl *webgl2.RenderingContext
}

func NewShader(gl *webgl2.RenderingContext, vertex_shader, fragment_shader string) (*Shader, error) {

	id := gl.CreateProgram()

	vertex := gl.CreateShader(webgl.VERTEX_SHADER)
	fragment := gl.CreateShader(webgl.FRAGMENT_SHADER)

	gl.ShaderSource(vertex, vertex_shader)
	gl.CompileShader(vertex)
	if !gl.GetShaderParameter(vertex, webgl.COMPILE_STATUS).Bool() {
		return nil, fmt.Errorf("failed to compile vertex shader: %s", *gl.GetShaderInfoLog(vertex))
	}

	gl.ShaderSource(fragment, fragment_shader)
	gl.CompileShader(fragment)
	if !gl.GetShaderParameter(fragment, webgl.COMPILE_STATUS).Bool() {
		return nil, fmt.Errorf("failed to compile fragment shader: %s", *gl.GetShaderInfoLog(fragment))
	}

	gl.AttachShader(id, vertex)
	gl.AttachShader(id, fragment)
	gl.LinkProgram(id)

	gl.DeleteShader(vertex)
	gl.DeleteShader(fragment)

	return &Shader{
		id: id,
		gl: gl,
	}, nil
}

func (s *Shader) Use() {
	s.gl.UseProgram(s.id)
}

func (s *Shader) SetBool(name string, value bool) {
	if value {
		s.gl.Uniform1i(s.gl.GetUniformLocation(s.id, name), 1)
	} else {
		s.gl.Uniform1i(s.gl.GetUniformLocation(s.id, name), 0)
	}
}

func (s *Shader) SetVec3(name string, arr []float32) {
	location := s.gl.GetUniformLocation(s.id, name)
	union := utils.ArrayToFloat32Array(arr)
	s.gl.Uniform3fv(location, union)
}

func (s *Shader) SetMat3(name string, mat mgl32.Mat3) {
	location := s.gl.GetUniformLocation(s.id, name)
	union := utils.ArrayToFloat32Array(mat[:])
	s.gl.UniformMatrix3fv(location, false, union)
}

func (s *Shader) SetMat4(name string, mat mgl32.Mat4) {
	location := s.gl.GetUniformLocation(s.id, name)
	union := utils.ArrayToFloat32Array(mat[:])
	s.gl.UniformMatrix4fv(location, false, union)
}

func (s *Shader) SetFloat(name string, value float32) {
	location := s.gl.GetUniformLocation(s.id, name)
	s.gl.Uniform1f(location, value)
}
