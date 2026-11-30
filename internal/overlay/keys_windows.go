package overlay

import "github.com/lumiocraft/lumio-tapcat/internal/cat"

// sideOf maps a Windows virtual-key code to the paw that should tap.
// Only this coarse left/right/both answer is used; the key itself is never
// stored, logged or sent anywhere.
func sideOf(vk uint32) cat.Side {
	switch {
	case vk == 0x20: // space
		return cat.SideBoth
	case vk >= 0x31 && vk <= 0x35: // 1-5
		return cat.SideLeft
	case vk >= 0x36 && vk <= 0x39, vk == 0x30: // 6-0
		return cat.SideRight
	}
	switch vk {
	case 'Q', 'W', 'E', 'R', 'T', 'A', 'S', 'D', 'F', 'G', 'Z', 'X', 'C', 'V', 'B',
		0x09, 0x14, 0x1B, 0xA0, 0xA2, 0xA4, 0x10, 0x11, 0x12, // tab caps esc shift ctrl alt
		0x70, 0x71, 0x72, 0x73, 0x74: // F1-F5
		return cat.SideLeft
	case 'Y', 'U', 'I', 'O', 'P', 'H', 'J', 'K', 'L', 'N', 'M',
		0x08, 0x0D, 0xA1, 0xA3, 0xA5, // backspace enter rshift rctrl ralt
		0xBA, 0xBB, 0xBC, 0xBD, 0xBE, 0xBF, 0xC0, 0xDB, 0xDC, 0xDD, 0xDE,
		0x25, 0x26, 0x27, 0x28, 0x2E, 0x24, 0x23, 0x21, 0x22, // arrows etc
		0x75, 0x76, 0x77, 0x78, 0x79, 0x7A, 0x7B: // F6-F12
		return cat.SideRight
	}
	return cat.SideAuto
}
