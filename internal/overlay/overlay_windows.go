//go:build windows

// Package overlay shows the cat in a transparent, always-on-top, click-through
// window on Windows using plain Win32 calls (no cgo, no GUI toolkit).
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/tapcat/internal/cat"
	"github.com/lumiocraft/tapcat/internal/migrate"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx      = user32.NewProc("CallNextHookEx")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")
	pPostMessage         = user32.NewProc("PostMessageW")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmLButtonDown = 0x0201
	wmMouseMove   = 0x0200
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmApp         = 0x8000
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205

	wsPopup          = 0x80000000
	wsExLayered      = 0x00080000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	whKeyboardLL     = 13
	wmKeyDown        = 0x0100
	wmSysKeyDown     = 0x0104
	ulwAlpha         = 2
	acSrcOver        = 0
	acSrcAlpha       = 1
	swShowNoActivate = 4
	swpNoSize        = 0x1
	swpNoMove        = 0x2
	swpNoActivate    = 0x10
	swpNoZOrder      = 0x4
	spiGetWorkArea   = 0x30
	mfString         = 0
	mfChecked        = 8
	mfGrayed         = 1
	mfSeparator      = 0x800
	mfPopup          = 0x10
	tpmRightButton   = 0x2
	tpmReturnCmd     = 0x100
	nimAdd           = 0
	nimModify        = 1
	nimDelete        = 2
	nifMessage       = 1
	nifIcon          = 2
	nifTip           = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idSizeBase = 10

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "TapCat"
	oldRunValue = "LumioTapCat"
	repoURL     = "https://github.com/lumiocraft/tapcat"
)

var hwndTopmost = ^uintptr(0) // HWND_TOPMOST (-1)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type kbdLLHookStruct struct {
	VkCode, ScanCode, Flags, Time uint32
	ExtraInfo                     uintptr
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Config is stored in %AppData%\TapCat\config.json.
type Config struct {
	X, Y  int32
	Scale float64
	Set   bool // X/Y were saved by the user
}

var sizes = []struct {
	Name  string
	Scale float64
}{{"Tiny", 0.6}, {"Small", 0.8}, {"Medium", 1.0}, {"Large", 1.4}}

type app struct {
	version   string
	hwnd      uintptr
	hook      uintptr
	cfg       Config
	model     *cat.Model
	rend      *cat.Renderer
	memDC     uintptr
	dib       uintptr
	oldBmp    uintptr
	bits      []byte
	prev      []byte
	last      time.Time
	interval  int
	paused    bool
	icon      uintptr
	taskbar   uint32
	posAtDn   rect
	dragStart point
	dragging  bool
	pressed   bool
	lastTop   time.Time
}

var theApp *app

func cfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "TapCat", "config.json")
}

// oldCfgPath is where versions before the rename kept the settings.
func oldCfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Lumio", "TapCat", "config.json")
}

func (a *app) loadConfig() {
	migrateAutorun()
	_, _ = migrate.CopyOnce(oldCfgPath(), cfgPath())
	a.cfg = Config{Scale: 1.0}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if a.cfg.Scale < 0.4 || a.cfg.Scale > 3 {
		a.cfg.Scale = 1.0
	}
}

func (a *app) saveConfig() {
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

// Run starts the overlay and blocks until the user quits.
// scale overrides the saved size when > 0.
func Run(version string, scale float64) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pSetProcessDPIAware.Call()
	name := u16(`Local\TapCatSingleton`)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil // already running, quietly do nothing
	}

	a := &app{version: version, model: cat.NewModel(time.Now().UnixNano()), last: time.Now(), interval: 50}
	theApp = a
	a.loadConfig()
	if scale > 0 {
		a.cfg.Scale = scale
	}
	a.rend = cat.NewRenderer(a.cfg.Scale)
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))

	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("TapCatWindow")
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cur, ClassName: cls}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	hwnd, _, e := pCreateWindowEx.Call(wsExLayered|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("TapCat"))), wsPopup,
		0, 0, uintptr(a.rend.W), uintptr(a.rend.H), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	a.makeSurface()
	a.placeInitial()
	a.draw()
	pShowWindow.Call(hwnd, swShowNoActivate)
	a.addTray()

	hook, _, e := pSetWindowsHookEx.Call(whKeyboardLL, syscall.NewCallback(hookProc), inst, 0)
	if hook == 0 {
		return fmt.Errorf("keyboard hook: %w", e)
	}
	a.hook = hook
	pSetTimer.Call(hwnd, timerID, uintptr(a.interval), 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	pUnhookWindowsHookEx.Call(a.hook)
	a.delTray()
	return nil
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

// makeSurface (re)creates the memory DC + DIB the frames are copied into.
func (a *app) makeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
	}
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.rend.W), Height: -int32(a.rend.H), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	pReleaseDC.Call(0, screen)
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.rend.W * a.rend.H * 4
	a.bits = unsafe.Slice((*byte)(ptr), n)
	a.prev = make([]byte, n)
}

func (a *app) placeInitial() {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	vx, _, _ := pGetSystemMetrics.Call(76)
	vy, _, _ := pGetSystemMetrics.Call(77)
	vw, _, _ := pGetSystemMetrics.Call(78)
	vh, _, _ := pGetSystemMetrics.Call(79)
	x := wa.Right - int32(a.rend.W) - 24
	y := wa.Bottom - int32(a.rend.H)
	if a.cfg.Set {
		cx, cy := a.cfg.X+int32(a.rend.W)/2, a.cfg.Y+int32(a.rend.H)/2
		if cx >= int32(vx) && cx < int32(vx)+int32(vw) && cy >= int32(vy) && cy < int32(vy)+int32(vh) {
			x, y = a.cfg.X, a.cfg.Y
		}
	}
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
}

// draw renders the current pose and pushes it to the layered window.
func (a *app) draw() {
	img := a.rend.Render(a.model.Pose())
	px := img.Pix
	// RGBA (premultiplied) -> BGRA (premultiplied)
	for i := 0; i+3 < len(px); i += 4 {
		a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.rend.W), int32(a.rend.H)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	pReleaseDC.Call(0, screen)
}

// dragStep moves the window while the left button is held and handles the
// release (save position after a drag, pet the cat after a plain click).
// It polls the button state so it works even if the cursor leaves the window.
func (a *app) dragStep() {
	if !a.pressed {
		return
	}
	st, _, _ := pGetAsyncKeyState.Call(0x01)
	var c point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&c)))
	dx, dy := c.X-a.dragStart.X, c.Y-a.dragStart.Y
	if !a.dragging && (dx > 4 || dx < -4 || dy > 4 || dy < -4) {
		a.dragging = true
	}
	if a.dragging {
		pSetWindowPos.Call(a.hwnd, 0, uintptr(a.posAtDn.Left+dx), uintptr(a.posAtDn.Top+dy), 0, 0, swpNoSize|swpNoActivate|swpNoZOrder)
	}
	if st&0x8000 == 0 { // released
		a.pressed = false
		if a.dragging {
			var r rect
			pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
			a.cfg.X, a.cfg.Y, a.cfg.Set = r.Left, r.Top, true
			a.saveConfig()
		} else {
			a.model.Pet()
		}
	}
}

func (a *app) tick() {
	a.dragStep()
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	a.model.Update(dt)
	a.draw()
	if a.pressed {
		a.model.Wake()
	}
	if iv := a.model.IntervalMS(); iv != a.interval {
		a.interval = iv
		pSetTimer.Call(a.hwnd, timerID, uintptr(iv), 0)
	}
	// Other topmost windows (the taskbar...) can steal the top spot; reclaim it.
	if now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

func hookProc(nCode, wParam, lParam uintptr) uintptr {
	if int32(uint32(nCode)) >= 0 && (wParam == wmKeyDown || wParam == wmSysKeyDown) {
		a := theApp
		if a != nil && !a.paused {
			k := (*kbdLLHookStruct)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
			a.model.OnKey(sideOf(k.VkCode))
			// Wake the frame loop right away instead of waiting for the next tick.
			if a.interval > 16 {
				a.interval = 16
				pSetTimer.Call(a.hwnd, timerID, 16, 0)
			}
		}
	}
	r, _, _ := pCallNextHookEx.Call(0, nCode, wParam, lParam)
	return r
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmLButtonDown:
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&a.dragStart)))
			pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&a.posAtDn)))
			a.dragging, a.pressed = false, true
			if a.interval > 16 {
				a.interval = 16
				pSetTimer.Call(hwnd, timerID, 16, 0)
			}
			return 0
		case wmLButtonUp:
			a.dragStep()
			return 0
		case wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			switch uint32(lParam & 0xffff) {
			case wmLButtonUp:
				a.model.Pet()
			case wmRButtonUp:
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			a.addTray()
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func (a *app) setAutorun(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
			_ = k.DeleteValue(oldRunValue)
		}
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	sub, _, _ := pCreatePopupMenu.Call()
	add := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(u16(text))))
	}
	add(menu, mfString|mfGrayed, 0, "TapCat "+a.version)
	add(menu, mfSeparator, 0, "")
	f := uintptr(mfString)
	if a.paused {
		f |= mfChecked
	}
	add(menu, f, idPause, "Pause (cat stops watching keys)")
	for i, s := range sizes {
		f := uintptr(mfString)
		if s.Scale == a.cfg.Scale {
			f |= mfChecked
		}
		add(sub, f, uintptr(idSizeBase+i), s.Name)
	}
	add(menu, mfPopup, sub, "Size")
	f = mfString
	if a.autorunOn() {
		f |= mfChecked
	}
	add(menu, f, idAutorun, "Start with Windows")
	add(menu, mfString, idGitHub, "TapCat on GitHub")
	add(menu, mfSeparator, 0, "")
	add(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(menu)
	if cmd != 0 {
		a.command(int(cmd))
	}
}

func (a *app) command(id int) {
	switch {
	case id == idPause:
		a.paused = !a.paused
		if a.paused {
			a.model.Sleep()
		} else {
			a.model.Pet()
		}
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.resize(sizes[id-idSizeBase].Scale)
	}
}

func (a *app) resize(scale float64) {
	if scale == a.cfg.Scale {
		return
	}
	var r rect
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
	oldW, oldH := int32(a.rend.W), int32(a.rend.H)
	a.cfg.Scale = scale
	a.rend = cat.NewRenderer(scale)
	a.makeSurface()
	// keep the cat's feet (bottom centre) where they were
	nx := r.Left + oldW/2 - int32(a.rend.W)/2
	ny := r.Top + oldH - int32(a.rend.H)
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(nx), uintptr(ny), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
	a.cfg.X, a.cfg.Y, a.cfg.Set = nx, ny, true
	a.saveConfig()
	a.draw()
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("TapCat")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(cat.Icon(32))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
	}
}

// makeIcon builds an HICON from a premultiplied RGBA image.
func makeIcon(img *image.RGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if color == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(ptr), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		bits[i], bits[i+1], bits[i+2], bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return icon
}

// migrateAutorun copies the startup entry of older versions (the old value
// name) to the new name once. It never overwrites the new value and leaves
// the old one in place; switching Start with Windows off or on removes it.
func migrateAutorun() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_, _ = migrate.CopyValueOnce(
		func(n string) (string, bool) { v, _, err := k.GetStringValue(n); return v, err == nil },
		func(n, v string) error { return k.SetStringValue(n, v) },
		oldRunValue, runValue)
}
