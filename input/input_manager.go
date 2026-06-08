package input

type Action int

const (
	MoveForward Action = iota
	MoveBackward
	MoveLeft
	MoveRight
	MoveUp
	MoveDown
)

type InputManager struct {
	actions            map[Action]bool
	keybinds           map[uint]Action
	mouse_dx, mouse_dy float32
}

// type InputManagerWebGL struct {
// 	InputManager
// 	mouse_event *htmlevent.MouseEvent
// }

func NewInputManager() *InputManager {
	im := &InputManager{
		actions:  make(map[Action]bool),
		keybinds: get_default_keybinds(),
		mouse_dx: 0,
		mouse_dy: 0,
	}

	// im.InitEvents()
	return im
}

func (im *InputManager) KeyDown(key uint) {
	if action, ok := im.keybinds[key]; ok {
		im.actions[action] = true
	}
}

func (im *InputManager) KeyUp(key uint) {
	if action, ok := im.keybinds[key]; ok {
		im.actions[action] = false
	}
}

func (im *InputManager) IsActionPressed(action Action) bool {
	return im.actions[action]
}

func (im *InputManager) MouseMove(dx, dy float32) {
	im.mouse_dx += dx
	im.mouse_dy += dy
}

func (im *InputManager) GetMouseDelta() (dx, dy float32) {
	dx, dy = im.mouse_dx, im.mouse_dy
	im.mouse_dx, im.mouse_dy = 0, 0
	return
}

func get_default_keybinds() map[uint]Action {
	return map[uint]Action{
		90: MoveForward,
		83: MoveBackward,
		81: MoveLeft,
		68: MoveRight,
		32: MoveUp,
		16: MoveDown,
	}
}
