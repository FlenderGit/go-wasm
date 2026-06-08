package plateform

import (
	"flender/wasm-webgl/input"
	"flender/wasm-webgl/render"
	"fmt"
	"syscall/js"

	"github.com/gowebapi/webapi"
	"github.com/gowebapi/webapi/dom"
	"github.com/gowebapi/webapi/dom/domcore"
	"github.com/gowebapi/webapi/graphics/webgl2"
	"github.com/gowebapi/webapi/html"
	"github.com/gowebapi/webapi/html/canvas"
	"github.com/gowebapi/webapi/html/htmlcommon"
	"github.com/gowebapi/webapi/html/htmlevent"
)

const (
	CANVAS_ID = "canvas"
	WIDTH     = 800
	HEIGHT    = 600
)

type WindowWebGL struct {
	window        *webapi.Window
	canvas        *canvas.HTMLCanvasElement
	gl            *webgl2.RenderingContext
	input_manager *input.InputManager
}

func NewWindowWebGL() (*WindowWebGL, error) {

	window := webapi.GetWindow()
	canvas, err := getCanvasById(CANVAS_ID)
	if err != nil {
		return nil, err
	}

	canvas.SetWidth(WIDTH)
	canvas.SetHeight(HEIGHT)

	context := canvas.GetContext("webgl2", nil)
	gl := webgl2.RenderingContextFromWrapper(context)

	w := &WindowWebGL{
		window:        window,
		canvas:        canvas,
		gl:            gl,
		input_manager: input.NewInputManager(),
	}

	w.hookPointerLock()

	return w, nil
}

func (wgl *WindowWebGL) GetResolution() (uint, uint) {
	return wgl.canvas.Width(), wgl.canvas.Height()
}

func (wgl *WindowWebGL) GetInputManager() *input.InputManager {
	return wgl.input_manager
}

func (wgl *WindowWebGL) Renderer(block_shader *render.Shader) *render.VoxelRenderer {
	return render.NewRenderer(wgl.gl, block_shader)
}

func (wgl *WindowWebGL) NewShader(vertex_shader, fragment_shader string) (*render.Shader, error) {
	return render.NewShader(wgl.gl, vertex_shader, fragment_shader)
}

func (wgl *WindowWebGL) hookPointerLock() {
	println("hookPointerLock")

	canvas := wgl.canvas
	window := wgl.window

	wgl.window.AddEventKeyDown(func(event *htmlevent.KeyboardEvent, currentTarget *webapi.Window) {
		wgl.input_manager.KeyDown(event.KeyCode())
	})
	wgl.window.AddEventKeyUp(func(event *htmlevent.KeyboardEvent, currentTarget *webapi.Window) {
		wgl.input_manager.KeyUp(event.KeyCode())
	})

	canvas.AddEventClick(func(event *htmlevent.MouseEvent, current_target *html.HTMLElement) {
		if webapi.GetDocument().PointerLockElement() != nil {
			return
		}
		canvas.RequestPointerLock()
	})

	e := func(event *htmlevent.MouseEvent, current_target *webapi.Window) {
		dx := float32(event.MovementX())
		dy := float32(event.MovementY())

		wgl.input_manager.MouseMove(dx, dy)
	}

	var tt js.Func
	canvas.AddEventClick(func(event *htmlevent.MouseEvent, currentTarget *html.HTMLElement) {
		canvas.RequestFullscreen(&dom.FullscreenOptions{
			NavigationUI: dom.AutoFullscreenNavigationUI,
		})
		canvas.RequestPointerLock()
	})

	window.Document().AddEventFullscreenChange(func(event *domcore.Event, currentTarget *webapi.Document) {
		if window.Document().FullscreenElement() == nil {
			window.JSValue().Call("removeEventListener", "mousemove", tt.Value)
			tt.Release()
			window.Document().ExitPointerLock()

			canvas.SetWidth(WIDTH)
			canvas.SetHeight(HEIGHT)
			wgl.gl.Viewport(0, 0, int(WIDTH), int(HEIGHT))
		} else {
			width := window.Screen().Width()
			height := window.Screen().Height()
			canvas.SetWidth(uint(width))
			canvas.SetHeight(uint(height))
			wgl.gl.Viewport(0, 0, int(width), int(height))
			tt = window.AddEventMouseMove(e)
		}
	})
}

func (w *WindowWebGL) Run(loopFn func(dt float32)) {
	var last_timestamp float64
	var frame_callback *htmlcommon.FrameRequestCallback
	render_frame_func := func(timestamp float64) {
		delta := float32((timestamp - last_timestamp) / 1000)
		loopFn(delta)
		webapi.GetWindow().RequestAnimationFrame(frame_callback)
		last_timestamp = timestamp
	}
	frame_callback = htmlcommon.FrameRequestCallbackToJS(render_frame_func)

	window := webapi.GetWindow()
	window.RequestAnimationFrame(frame_callback)
}

func getCanvasById(id string) (*canvas.HTMLCanvasElement, error) {
	doc := webapi.GetWindow().Document()
	canvasElement := doc.GetElementById(id)
	if canvasElement.JSValue().IsUndefined() {
		return nil, fmt.Errorf("canvas with id %s not found", id)
	}
	return canvas.HTMLCanvasElementFromWrapper(canvasElement), nil
}
