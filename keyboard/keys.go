//go:build attiny85 || !baremetal

package keyboard

// Modifiers is a bit set of modifier keys.
type Modifiers uint8

const (
	ModControlLeft Modifiers = 1 << iota
	ModShiftLeft
	ModAltLeft
	ModGUILeft
	ModControlRight
	ModShiftRight
	ModAltRight
	ModGUIRight
)

// Key identifies a key by its position on a US keyboard. The values are defined
// in chapter 10 (Keyboard/Keypad Page) of the USB HID Usage Tables.
type Key uint8

const (
	KeyA          Key = 4
	KeyB          Key = 5
	KeyC          Key = 6
	KeyD          Key = 7
	KeyE          Key = 8
	KeyF          Key = 9
	KeyG          Key = 10
	KeyH          Key = 11
	KeyI          Key = 12
	KeyJ          Key = 13
	KeyK          Key = 14
	KeyL          Key = 15
	KeyM          Key = 16
	KeyN          Key = 17
	KeyO          Key = 18
	KeyP          Key = 19
	KeyQ          Key = 20
	KeyR          Key = 21
	KeyS          Key = 22
	KeyT          Key = 23
	KeyU          Key = 24
	KeyV          Key = 25
	KeyW          Key = 26
	KeyX          Key = 27
	KeyY          Key = 28
	KeyZ          Key = 29
	Key1          Key = 30
	Key2          Key = 31
	Key3          Key = 32
	Key4          Key = 33
	Key5          Key = 34
	Key6          Key = 35
	Key7          Key = 36
	Key8          Key = 37
	Key9          Key = 38
	Key0          Key = 39
	KeyEnter      Key = 40
	KeyEscape     Key = 41
	KeyBackspace  Key = 42
	KeyTab        Key = 43
	KeySpace      Key = 44
	KeyCapsLock   Key = 57
	KeyF1         Key = 58
	KeyF2         Key = 59
	KeyF3         Key = 60
	KeyF4         Key = 61
	KeyF5         Key = 62
	KeyF6         Key = 63
	KeyF7         Key = 64
	KeyF8         Key = 65
	KeyF9         Key = 66
	KeyF10        Key = 67
	KeyF11        Key = 68
	KeyF12        Key = 69
	KeyInsert     Key = 73
	KeyHome       Key = 74
	KeyPageUp     Key = 75
	KeyDelete     Key = 76
	KeyEnd        Key = 77
	KeyPageDown   Key = 78
	KeyArrowRight Key = 79
	KeyArrowLeft  Key = 80
	KeyArrowDown  Key = 81
	KeyArrowUp    Key = 82
)
