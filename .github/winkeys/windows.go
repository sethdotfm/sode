package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	sendInput                = user32.NewProc("SendInput")
	enumWindows              = user32.NewProc("EnumWindows")
	isWindowVisible          = user32.NewProc("IsWindowVisible")
	getWindowText            = user32.NewProc("GetWindowTextW")
	getClassName             = user32.NewProc("GetClassNameW")
	getForegroundWindow      = user32.NewProc("GetForegroundWindow")
	setForegroundWindow      = user32.NewProc("SetForegroundWindow")
	showWindow               = user32.NewProc("ShowWindow")
	setCursorPos             = user32.NewProc("SetCursorPos")
	mouseEvent               = user32.NewProc("mouse_event")
	postMessage              = user32.NewProc("PostMessageW")
	loadKeyboardLayout       = user32.NewProc("LoadKeyboardLayoutW")
	getKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	getWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	setProcessDPIAware       = user32.NewProc("SetProcessDPIAware")
)

func init() { setProcessDPIAware.Call() }

// key is a scan code, the place of the key on the keyboard. ext marks the keys that send E0 first.
type key struct {
	scan uint16
	ext  bool
}

var (
	keyEsc       = key{0x01, false}
	key9         = keyDigit(9)
	keyBackspace = key{0x0E, false}
	keyQ         = key{0x10, false}
	keyCtrl      = key{0x1D, false}
	keyShift     = key{0x2A, false}
	keyAlt       = key{0x38, false}
	keyAltGr     = key{0x38, true}
	keyPgUp      = key{0x49, true}
)

func keyDigit(n int) key { return key{uint16(n + 1), false} }

// keyInput is the INPUT struct with a KEYBDINPUT, padded to the size of the largest member of its union.
type keyInput struct {
	kind  uint32
	_     uint32
	vk    uint16
	scan  uint16
	flags uint32
	time  uint32
	_     uint32
	extra uintptr
	_     [8]byte
}

func send(k key, up bool) {
	in := keyInput{kind: 1, scan: k.scan, flags: 0x8} // INPUT_KEYBOARD, KEYEVENTF_SCANCODE
	if k.ext {
		in.flags |= 0x1
	}
	if up {
		in.flags |= 0x2
	}
	if n, _, err := sendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in)); n != 1 {
		log.Fatalf("SendInput: %v", err)
	}
	time.Sleep(25 * time.Millisecond) // the pace of a fast hand
}

// press holds mods down, presses k and lets all go.
func press(k key, mods ...key) {
	for _, m := range mods {
		send(m, false)
	}
	send(k, false)
	send(k, true)
	for i := len(mods) - 1; i >= 0; i-- {
		send(mods[i], true)
	}
}

func click(x, y int) {
	setCursorPos.Call(uintptr(x), uintptr(y))
	time.Sleep(50 * time.Millisecond)
	mouseEvent.Call(0x2, 0, 0, 0, 0)
	mouseEvent.Call(0x4, 0, 0, 0, 0)
}

func text(p *syscall.LazyProc, hwnd uintptr) string {
	buf := make([]uint16, 512)
	p.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func frontTitle() string {
	h, _, _ := getForegroundWindow.Call()
	return text(getWindowText, h)
}

// browserWindow is the visible browser window with one of the check's tabs in its title.
func browserWindow() (found uintptr) {
	enumWindows.Call(syscall.NewCallback(func(h, _ uintptr) uintptr {
		cls, title := text(getClassName, h), text(getWindowText, h)
		vis, _, _ := isWindowVisible.Call(h)
		if vis != 0 && (cls == "Chrome_WidgetWin_1" || cls == "MozillaWindowClass") && (strings.HasPrefix(title, "Tab ") || strings.HasPrefix(title, "Sode")) {
			found = h
			return 0
		}
		return 1
	}), 0)
	return found
}

func bringToFront() bool {
	h := browserWindow()
	if h == 0 {
		return false
	}
	showWindow.Call(h, 3) // SW_MAXIMIZE
	setForegroundWindow.Call(h)
	time.Sleep(300 * time.Millisecond)
	f, _, _ := getForegroundWindow.Call()
	if f == h {
		return true
	}
	// Windows lets only a program with the last input take the front.
	press(keyAlt)
	setForegroundWindow.Call(h)
	time.Sleep(300 * time.Millisecond)
	f, _, _ = getForegroundWindow.Call()
	return f == h
}

const german = "00000407"

// useGerman gives the browser window the German layout, as the language bar does.
func useGerman() error {
	id, _ := syscall.UTF16PtrFromString(german)
	hkl, _, err := loadKeyboardLayout.Call(uintptr(unsafe.Pointer(id)), 0)
	if hkl == 0 {
		return fmt.Errorf("Windows does not load the German layout: %w", err)
	}
	h := browserWindow()
	thread, _, _ := getWindowThreadProcessID.Call(h, 0)
	postMessage.Call(h, 0x50, 0, hkl) // WM_INPUTLANGCHANGEREQUEST
	if !until(3*time.Second, func() bool { now, _, _ := getKeyboardLayout.Call(thread); return now&0xFFFF == 0x407 }) {
		return errors.New("the browser window does not change to the German layout")
	}
	return nil
}

// screenshot saves the whole screen, so the picture shows the tabs and the menu too.
func screenshot(path string) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", `Add-Type -AssemblyName System.Drawing, System.Windows.Forms
$b = [System.Windows.Forms.SystemInformation]::VirtualScreen
$i = New-Object System.Drawing.Bitmap $b.Width, $b.Height
[System.Drawing.Graphics]::FromImage($i).CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
$i.Save($env:WINKEYS_SHOT, [System.Drawing.Imaging.ImageFormat]::Png)`)
	cmd.Env = append(os.Environ(), "WINKEYS_SHOT="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Fatalf("screenshot: %v: %s", err, out)
	}
}
