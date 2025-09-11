//go:build windows
// +build windows

package main

import (
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procSetWindowTextW   = user32.NewProc("SetWindowTextW")
	procSendMessageW     = user32.NewProc("SendMessageW")
	procSetTimer         = user32.NewProc("SetTimer")
	procKillTimer        = user32.NewProc("KillTimer")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procLoadCursorW      = user32.NewProc("LoadCursorW")
	procMessageBoxW      = user32.NewProc("MessageBoxW")
	procSetForegroundWnd = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop = user32.NewProc("BringWindowToTop")
	procSetFocus         = user32.NewProc("SetFocus")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	CW_USEDEFAULT       = 0x80000000 - 1
	SW_SHOW             = 5
	WM_DESTROY          = 0x0002
	WM_COMMAND          = 0x0111
	WM_TIMER            = 0x0113

	BN_CLICKED = 0
	LBN_DBLCLK = 2

	WS_CHILD   = 0x40000000
	WS_VISIBLE = 0x10000000

	LB_RESETCONTENT = 0x0184
	LB_ADDSTRING    = 0x0180
	LB_GETCURSEL    = 0x0188

	IDC_ARROW = 32512
	MB_OK     = 0x00000000

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	SWP_NOSIZE     = 0x0001
	SWP_NOZORDER   = 0x0004
	SWP_SHOWWINDOW = 0x0040
)

type WndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

type RECT struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type Msg struct {
	hwnd    syscall.Handle
	message uint32
	wparam  uintptr
	lparam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

var (
	mainHWND     syscall.Handle
	btnStartHWND syscall.Handle
	btnStopHWND  syscall.Handle
	btnQuitHWND  syscall.Handle
	listHWND     syscall.Handle
)

func utf16Ptr(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }

func refreshList() {
	if listHWND == 0 {
		return
	}
	procSendMessageW.Call(uintptr(listHWND), LB_RESETCONTENT, 0, 0)
	profiles := store.list()
	for _, p := range profiles {
		name := p.Title
		if name == "" {
			name = p.NonceId
		}
		if name == "" {
			name = p.URL
		}
		procSendMessageW.Call(uintptr(listHWND), LB_ADDSTRING, 0, uintptr(unsafe.Pointer(utf16Ptr(name))))
	}
}

func wndProc(hwnd syscall.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	case WM_COMMAND:
		ctrlID := uint16(wparam & 0xFFFF)
		notify := uint16((wparam >> 16) & 0xFFFF)
		switch ctrlID {
		case 1001:
			listenMu.Lock()
			isListening = true
			listenMu.Unlock()
		case 1002:
			listenMu.Lock()
			isListening = false
			listenMu.Unlock()
		case 1003:
			procPostQuitMessage.Call(0)
		case 1004:
			if notify == LBN_DBLCLK {
				idx, _, _ := procSendMessageW.Call(uintptr(listHWND), LB_GETCURSEL, 0, 0)
				i := int32(idx)
				if i >= 0 {
					profiles := store.list()
					if int(i) < len(profiles) {
						p := profiles[i]
						fn := p.Title
						if fn == "" {
							fn = p.NonceId
						}
						if fn == "" {
							fn = strconv.Itoa(int(time.Now().Unix()))
						}
						key := 0
						if p.Key != "" {
							if v, err := strconv.Atoi(p.Key); err == nil {
								key = v
							}
						}
						go download_command(DownloadCommandArgs{URL: p.URL, DecryptKey: key, Filename: fn + ".mp4"})
					}
				}
			}
		}
		return 0
	case WM_TIMER:
		if wparam == 1 {
			refreshList()
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return r
}

// minimal desktop UI with controls
func startDesktopUI() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className := utf16Ptr("WXChannelUIClass")
	// 填充窗口类参数
	var hInst syscall.Handle
	if r1, _, _ := procGetModuleHandleW.Call(0); r1 != 0 {
		hInst = syscall.Handle(r1)
	}
	cur, _, _ := procLoadCursorW.Call(0, uintptr(IDC_ARROW))
	wc := WndClassEx{
		cbSize:        uint32(unsafe.Sizeof(WndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hCursor:       syscall.Handle(cur),
		hbrBackground: syscall.Handle(6), // COLOR_WINDOW+1
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title := utf16Ptr("视频号下载控制台")
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), WS_OVERLAPPEDWINDOW,
		CW_USEDEFAULT, CW_USEDEFAULT, 760, 480, 0, 0, uintptr(hInst), 0)
	if hwnd == 0 {
		msg := utf16Ptr("创建窗口失败")
		cap := utf16Ptr("错误")
		procMessageBoxW.Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(cap)), MB_OK)
		return
	}
	mainHWND = syscall.Handle(hwnd)

	// 居中并确保窗口在屏幕范围内
	sw, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	sh, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)
	screenW := int32(sw)
	screenH := int32(sh)
	winW := int32(760)
	winH := int32(480)
	x := (screenW - winW) / 2
	y := (screenH - winH) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	procSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(winW), uintptr(winH), SWP_NOZORDER|SWP_SHOWWINDOW)

	// 再次检查是否在屏幕内
	var rc RECT
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	if rc.Left >= screenW || rc.Top >= screenH || rc.Right <= 0 || rc.Bottom <= 0 {
		// 强制放到(0,0)
		procSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(winW), uintptr(winH), SWP_NOZORDER|SWP_SHOWWINDOW)
	}

	// 创建三个按钮
	btnStartHWND = syscall.Handle(createChild("BUTTON", "开始监听", 20, 20, 100, 28, mainHWND, 1001))
	btnStopHWND = syscall.Handle(createChild("BUTTON", "结束监听", 140, 20, 100, 28, mainHWND, 1002))
	btnQuitHWND = syscall.Handle(createChild("BUTTON", "退出程序", 260, 20, 100, 28, mainHWND, 1003))
	// 列表框（双击下载）
	listHWND = syscall.Handle(createChild("LISTBOX", "", 20, 60, 700, 360, mainHWND, 1004))

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWnd.Call(hwnd)
	procSetFocus.Call(hwnd)

	// 定时刷新列表
	procSetTimer.Call(uintptr(mainHWND), 1, 1200, 0)

	var m Msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	procKillTimer.Call(uintptr(mainHWND), 1)
}

func createChild(cls, text string, x, y, w, h int, parent syscall.Handle, id uint16) uintptr {
	clsPtr := utf16Ptr(cls)
	txtPtr := utf16Ptr(text)
	style := uint32(WS_CHILD | WS_VISIBLE)
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(clsPtr)), uintptr(unsafe.Pointer(txtPtr)), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(parent), uintptr(id), 0, 0)
	return hwnd
}
