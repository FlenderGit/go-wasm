package utils

import (
	"syscall/js"

	"github.com/gowebapi/webapi/graphics/webgl2"
)

func ArrayToFloat32Array(arr []float32) *webgl2.Union {
	vertexData := js.Global().Get("Float32Array").New(len(arr))
	for i, v := range arr {
		vertexData.SetIndex(i, v)
	}
	return webgl2.UnionFromJS(vertexData)
}

func ArrayToUint8Array(arr []byte) *webgl2.Union {
	uint8Array := js.Global().Get("Uint8Array").New(len(arr))
	js.CopyBytesToJS(uint8Array, arr)
	return webgl2.UnionFromJS(uint8Array)
}

func ArrayToUint32Array(arr []uint32) *webgl2.Union {
	uint32Array := js.Global().Get("Uint32Array").New(len(arr))
	for i, v := range arr {
		uint32Array.SetIndex(i, v)
	}
	return webgl2.UnionFromJS(uint32Array)
}
