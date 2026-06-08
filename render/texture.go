package render

import (
	"flender/wasm-webgl/utils"

	"github.com/gowebapi/webapi/graphics/webgl"
	"github.com/gowebapi/webapi/graphics/webgl2"
)

type Texture interface{}

func NewTextureFromBytes(gl *webgl2.RenderingContext, data []byte, width, height int) *webgl.Texture {
	texture := gl.CreateTexture()
	gl.BindTexture(webgl.TEXTURE_2D, texture)

	union := utils.ArrayToUint8Array(data)

	gl.TexImage2D(
		webgl.TEXTURE_2D,
		0,
		int(webgl.RGBA),
		width,
		height,
		0,
		webgl.RGBA,
		webgl.UNSIGNED_BYTE,
		union,
	)

	// Parameters
	gl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_WRAP_S, int(webgl.CLAMP_TO_EDGE))
	gl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_WRAP_T, int(webgl.CLAMP_TO_EDGE))
	gl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_MIN_FILTER, int(webgl.LINEAR))
	gl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_MAG_FILTER, int(webgl.LINEAR))

	return texture
}
