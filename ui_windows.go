//go:build windows
// +build windows

package main

import (
	"fmt"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	gdi32                = syscall.NewLazyDLL("gdi32.dll")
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
	// GDI functions for drawing
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procSelectObject     = gdi32.NewProc("SelectObject")
	procRectangle        = gdi32.NewProc("Rectangle")
	procDrawTextW        = user32.NewProc("DrawTextW")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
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

	// ListBox styles
	LBS_NOTIFY = 0x0001

	// ListView styles/messages
	LVS_REPORT                   = 0x0001
	LVS_SINGLESEL                = 0x0004
	LVS_SHOWSELALWAYS            = 0x0008
	LVS_NOSORTHEADER             = 0x8000
	LVS_OWNERDRAWFIXED           = 0x0400
	LVM_FIRST                    = 0x1000
	LVM_SETEXTENDEDLISTVIEWSTYLE = LVM_FIRST + 54
	LVS_EX_FULLROWSELECT         = 0x00000020
	LVS_EX_GRIDLINES             = 0x00000001
	LVM_INSERTCOLUMNW            = LVM_FIRST + 27
	LVM_INSERTITEMW              = LVM_FIRST + 77
	LVM_SETITEMW                 = LVM_FIRST + 76
	LVM_DELETEALLITEMS           = LVM_FIRST + 9
	LVM_GETITEMRECT              = LVM_FIRST + 14
	LVM_HITTEST                  = LVM_FIRST + 18

	WM_NOTIFY      = 0x004E
	WM_DRAWITEM    = 0x002B
	WM_MEASUREITEM = 0x002C
	WM_LBUTTONDOWN = 0x0201

	IDC_ARROW = 32512
	MB_OK     = 0x00000000

	// GDI constants
	TRANSPARENT = 1
	OPAQUE      = 2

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

type NMHDR struct {
	hwndFrom syscall.Handle
	idFrom   uintptr
	code     uint32
}

type NMITEMACTIVATE struct {
	hdr      NMHDR
	iItem    int32
	iSubItem int32
	x        int32
	y        int32
	cKey     int32
	uChanged uint32
	hdrItem  uintptr
}

type LVCOLUMN struct {
	Mask       uint32
	Fmt        int32
	Cx         int32
	PszText    *uint16
	CchTextMax int32
	ISubItem   int32
	IImage     int32
	IOrder     int32
}

type LVITEM struct {
	Mask       uint32
	IItem      int32
	ISubItem   int32
	State      uint32
	StateMask  uint32
	PszText    *uint16
	CchTextMax int32
	IImage     int32
	LParam     uintptr
}

const (
	LVCF_TEXT    = 0x0004
	LVCF_WIDTH   = 0x0002
	LVCF_SUBITEM = 0x0008
	LVIF_TEXT    = 0x0001
)

type DRAWITEMSTRUCT struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	HwndItem   syscall.Handle
	HDC        syscall.Handle
	RcItem     RECT
	ItemData   uintptr
}

type LVHITTESTINFO struct {
	Pt       struct{ x, y int32 }
	Flags    uint32
	IItem    int32
	ISubItem int32
}

var (
	mainHWND syscall.Handle
	listHWND syscall.Handle
)

func utf16Ptr(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }

func refreshList() {
	if listHWND == 0 {
		return
	}
	// For ListView: clear and refill
	procSendMessageW.Call(uintptr(listHWND), LVM_DELETEALLITEMS, 0, 0)
	profiles := store.list()
	fmt.Printf("刷新列表，共 %d 个视频\n", len(profiles))
	for i, p := range profiles {
		name := p.Title
		if name == "" {
			name = p.NonceId
		}
		if name == "" {
			name = p.URL
		}
		fmt.Printf("添加视频: %s\n", name)
		// insert item (column 0)
		li := LVITEM{Mask: LVIF_TEXT, IItem: int32(i), ISubItem: 0, PszText: utf16Ptr(name)}
		procSendMessageW.Call(uintptr(listHWND), LVM_INSERTITEMW, 0, uintptr(unsafe.Pointer(&li)))
		// set subitem 1 text to "下载"
		action := LVITEM{Mask: LVIF_TEXT, IItem: int32(i), ISubItem: 1, PszText: utf16Ptr("下载")}
		procSendMessageW.Call(uintptr(listHWND), LVM_SETITEMW, 0, uintptr(unsafe.Pointer(&action)))
	}
}

func wndProc(hwnd syscall.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	case WM_COMMAND:
		ctrlID := uint16(wparam & 0xFFFF)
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
			// 退出按钮已移除，不执行
		case 1004:
			// handled in WM_NOTIFY for subitem click
		}
		return 0
	case WM_NOTIFY:
		// handle listview clicks on the "下载"列
		nm := (*NMITEMACTIVATE)(unsafe.Pointer(lparam))
		if nm.hdr.idFrom == 1004 {
			fmt.Printf("收到 ListView 通知消息，代码: %d\n", nm.hdr.code)
			// NM_CLICK == 0xFFFFFFFE, NM_DBLCLK == 0xFFFFFFFD
			if nm.hdr.code == 0xFFFFFFFE || nm.hdr.code == 0xFFFFFFFD {
				i := nm.iItem
				sub := nm.iSubItem
				fmt.Printf("点击项目: %d, 子项: %d\n", i, sub)
				// 支持点击下载列或双击任意位置
				if (i >= 0 && sub == 1) || (i >= 0 && nm.hdr.code == 0xFFFFFFFD) {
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
						fmt.Printf("开始下载视频: %s\n", fn)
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

	// 创建两个按钮（开始/结束监听），不再创建“退出程序”按钮
	_ = syscall.Handle(createChild("BUTTON", "开始监听", 20, 20, 100, 28, mainHWND, 1001))
	_ = syscall.Handle(createChild("BUTTON", "结束监听", 140, 20, 100, 28, mainHWND, 1002))
	// 列表视图（带 操作 列）
	listHWND = syscall.Handle(createChild("SysListView32", "", 20, 60, 700, 360, mainHWND, 1004))
	// 设置扩展样式
	procSendMessageW.Call(uintptr(listHWND), LVM_SETEXTENDEDLISTVIEWSTYLE, 0, uintptr(LVS_EX_FULLROWSELECT|LVS_EX_GRIDLINES))
	// 插入两列：标题、操作
	col0 := LVCOLUMN{Mask: LVCF_TEXT | LVCF_WIDTH, Cx: 520, PszText: utf16Ptr("视频标题")}
	procSendMessageW.Call(uintptr(listHWND), LVM_INSERTCOLUMNW, 0, uintptr(unsafe.Pointer(&col0)))
	col1 := LVCOLUMN{Mask: LVCF_TEXT | LVCF_WIDTH | LVCF_SUBITEM, Cx: 120, PszText: utf16Ptr("下载"), ISubItem: 1}
	procSendMessageW.Call(uintptr(listHWND), LVM_INSERTCOLUMNW, 1, uintptr(unsafe.Pointer(&col1)))

	// 添加调试：强制刷新一次列表
	fmt.Println("面板已启动，开始监听视频...")

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWnd.Call(hwnd)
	procSetFocus.Call(hwnd)

	// 定时刷新列表
	procSetTimer.Call(uintptr(mainHWND), 1, 1200, 0)

	// 默认开启监听，并触发一次初始刷新
	listenMu.Lock()
	isListening = true
	listenMu.Unlock()
	fmt.Printf("监听状态已设置为: %v\n", isListening)
	refreshList()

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
	if cls == "LISTBOX" {
		style |= LBS_NOTIFY
	}
	if cls == "SysListView32" {
		style |= LVS_REPORT | LVS_SINGLESEL | LVS_SHOWSELALWAYS | LVS_NOSORTHEADER
	}
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(clsPtr)), uintptr(unsafe.Pointer(txtPtr)), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(parent), uintptr(id), 0, 0)
	return hwnd
}

// drawButton draws a custom button in the ListView
func drawButton(dis *DRAWITEMSTRUCT) {
	// Create button brush (light blue)
	brush, _, _ := procCreateSolidBrush.Call(0x00C0C0FF) // RGB(255, 192, 192)
	defer procDeleteObject.Call(brush)

	// Select brush and draw rectangle
	oldBrush, _, _ := procSelectObject.Call(uintptr(dis.HDC), brush)
	defer procSelectObject.Call(uintptr(dis.HDC), oldBrush)

	// Draw button rectangle
	procRectangle.Call(uintptr(dis.HDC),
		uintptr(dis.RcItem.Left+2), uintptr(dis.RcItem.Top+2),
		uintptr(dis.RcItem.Right-2), uintptr(dis.RcItem.Bottom-2))

	// Set text color and background mode
	procSetTextColor.Call(uintptr(dis.HDC), 0x00000000) // Black text
	procSetBkMode.Call(uintptr(dis.HDC), TRANSPARENT)

	// Draw "下载" text
	text := utf16Ptr("下载")
	rect := dis.RcItem
	rect.Left += 4
	rect.Top += 2
	rect.Right -= 4
	rect.Bottom -= 2
	procDrawTextW.Call(uintptr(dis.HDC),
		uintptr(unsafe.Pointer(text)), uintptr(0xFFFFFFFF),
		uintptr(unsafe.Pointer(&rect)),
		0x00000001|0x00000004) // DT_CENTER | DT_VCENTER
}
