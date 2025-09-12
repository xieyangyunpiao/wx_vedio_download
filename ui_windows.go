//go:build windows
// +build windows

package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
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
	procCreateFontW      = gdi32.NewProc("CreateFontW")
	procGetStockObject   = gdi32.NewProc("GetStockObject")
	procSetBkColor       = gdi32.NewProc("SetBkColor")
	procRoundRect        = gdi32.NewProc("RoundRect")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	CW_USEDEFAULT       = 0x80000000 - 1
	SW_SHOW             = 5
	WM_DESTROY          = 0x0002
	WM_COMMAND          = 0x0111
	WM_TIMER            = 0x0113
	WM_PAINT            = 0x000F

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
	LVM_GETITEMCOUNT             = LVM_FIRST + 4
	LVM_GETNEXTITEM              = LVM_FIRST + 12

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

	LVM_GETITEMTEXTW = LVM_FIRST + 115

	// ListView item states
	LVIS_SELECTED = 0x0002

	// GDI stock objects
	NULL_BRUSH = 5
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
	LVIF_STATE   = 0x0008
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
	mainHWND      syscall.Handle
	listHWND      syscall.Handle
	statusHWND    syscall.Handle
	listenBtnHWND syscall.Handle
	stopBtnHWND   syscall.Handle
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
		case 1001: // 开始监听
			listenMu.Lock()
			isListening = true
			listenMu.Unlock()
			updateStatus("监听已启动")
			// 更新按钮状态
			procSetWindowTextW.Call(uintptr(listenBtnHWND), uintptr(unsafe.Pointer(utf16Ptr("监听中..."))))
			procSetWindowTextW.Call(uintptr(stopBtnHWND), uintptr(unsafe.Pointer(utf16Ptr("停止监听"))))
		case 1002: // 停止监听
			listenMu.Lock()
			isListening = false
			listenMu.Unlock()
			updateStatus("监听已停止")
			// 更新按钮状态
			procSetWindowTextW.Call(uintptr(listenBtnHWND), uintptr(unsafe.Pointer(utf16Ptr("开始监听"))))
			procSetWindowTextW.Call(uintptr(stopBtnHWND), uintptr(unsafe.Pointer(utf16Ptr("已停止"))))
		case 1004:
			// handled in WM_NOTIFY for subitem click
		}
		return 0
	case WM_NOTIFY:
		// 响应 ListView 的点击和双击事件，确保"下载"按钮可用
		nm := (*NMITEMACTIVATE)(unsafe.Pointer(lparam))
		if nm.hdr.idFrom == 1004 {
			fmt.Printf("收到 ListView 通知消息，代码: %d\n", nm.hdr.code)
			i := nm.iItem
			sub := nm.iSubItem
			fmt.Printf("点击项目: %d, 子项: %d\n", i, sub)
			// 只要点击有效行（i >= 0），都允许下载
			if i >= 0 {
				profiles := store.list()
				if int(i) < len(profiles) {
					p := profiles[i]
					fn := p.Title
					if fn == "" {
						fn = p.NonceId
					}
					if fn == "" && p.URL != "" {
						u := p.URL
						parts := strings.Split(u, "/")
						fn = parts[len(parts)-1]
						if fn == "" {
							fn = strconv.Itoa(int(time.Now().Unix()))
						}
					}
					if fn == "" {
						fn = strconv.Itoa(int(time.Now().Unix()))
					}
					fmt.Printf("开始下载视频: %s\n", fn)
					updateStatus(fmt.Sprintf("正在下载: %s", fn))
					key := 0
					if p.Key != "" {
						if v, err := strconv.Atoi(p.Key); err == nil {
							key = v
						}
					}
					go func() {
						download_command(DownloadCommandArgs{URL: p.URL, DecryptKey: key, Filename: fn + ".mp4"})
						updateStatus(fmt.Sprintf("下载完成: %s", fn))
					}()
				}
			}
		}
		return 0
	case WM_TIMER:
		if wparam == 1 {
			refreshList()
		}
		return 0
	case WM_DRAWITEM:
		dis := (*DRAWITEMSTRUCT)(unsafe.Pointer(lparam))
		if dis.CtlID == 1004 { // ListView
			drawButton(dis)
			return 1
		}
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return r
}

func updateStatus(text string) {
	if statusHWND != 0 {
		procSetWindowTextW.Call(uintptr(statusHWND), uintptr(unsafe.Pointer(utf16Ptr(text))))
	}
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
		hbrBackground: syscall.Handle(15), // COLOR_BTNFACE+1
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title := utf16Ptr("老斜的微信视频号下载器")
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), WS_OVERLAPPEDWINDOW,
		CW_USEDEFAULT, CW_USEDEFAULT, 1000, 600, 0, 0, uintptr(hInst), 0)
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
	winW := int32(1000)
	winH := int32(600)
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

	// 创建两个按钮（开始/结束监听）
	listenBtnHWND = createChild("BUTTON", "开始监听", 20, 50, 100, 30, mainHWND, 1001)
	stopBtnHWND = createChild("BUTTON", "停止监听", 130, 50, 100, 30, mainHWND, 1002)

	// 为按钮设置更好的字体
	btnFont, _, _ := procCreateFontW.Call(30, 0, 0, 0, 400, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16Ptr("Microsoft YaHei"))))
	procSendMessageW.Call(uintptr(listenBtnHWND), 0x0030, btnFont, 0)
	procSendMessageW.Call(uintptr(stopBtnHWND), 0x0030, btnFont, 0)

	// 状态栏
	statusHWND = createChild("STATIC", "就绪", 20, 430, 760, 20, mainHWND, 1006)
	// 状态栏字体
	statusFont, _, _ := procCreateFontW.Call(22, 0, 0, 0, 400, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16Ptr("Microsoft YaHei"))))
	procSendMessageW.Call(uintptr(statusHWND), 0x0030, statusFont, 0)

	// 列表视图（带 操作 列）
	listHWND = createChild("SysListView32", "", 20, 90, 760, 330, mainHWND, 1004)
	// 设置扩展样式
	procSendMessageW.Call(uintptr(listHWND), LVM_SETEXTENDEDLISTVIEWSTYLE, 0, uintptr(LVS_EX_FULLROWSELECT|LVS_EX_GRIDLINES))
	// 插入两列：标题、操作
	col0 := LVCOLUMN{Mask: LVCF_TEXT | LVCF_WIDTH, Cx: 600, PszText: utf16Ptr("视频标题")}
	procSendMessageW.Call(uintptr(listHWND), LVM_INSERTCOLUMNW, 0, uintptr(unsafe.Pointer(&col0)))
	col1 := LVCOLUMN{Mask: LVCF_TEXT | LVCF_WIDTH | LVCF_SUBITEM, Cx: 120, PszText: utf16Ptr("操作"), ISubItem: 1}
	procSendMessageW.Call(uintptr(listHWND), LVM_INSERTCOLUMNW, 1, uintptr(unsafe.Pointer(&col1)))

	// 添加调试：强制刷新一次列表
	fmt.Println("面板已启动，开始监听视频...")

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWnd.Call(hwnd)
	procSetFocus.Call(hwnd)

	// 定时刷新列表
	procSetTimer.Call(uintptr(mainHWND), 1, 1000, 0)

	// 默认开启监听，并触发一次初始刷新
	listenMu.Lock()
	isListening = true
	listenMu.Unlock()
	fmt.Printf("监听状态已设置为: %v\n", isListening)
	updateStatus("监听已启动")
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

func createChild(cls, text string, x, y, w, h int, parent syscall.Handle, id uint16) syscall.Handle {
	clsPtr := utf16Ptr(cls)
	txtPtr := utf16Ptr(text)
	style := uint32(WS_CHILD | WS_VISIBLE)
	if cls == "LISTBOX" {
		style |= LBS_NOTIFY
	}
	if cls == "SysListView32" {
		style |= LVS_REPORT | LVS_SINGLESEL | LVS_SHOWSELALWAYS | LVS_NOSORTHEADER
	}
	if cls == "BUTTON" {
		style |= 0x0001 // BS_PUSHBUTTON
	}
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(clsPtr)), uintptr(unsafe.Pointer(txtPtr)), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(parent), uintptr(id), 0, 0)
	return syscall.Handle(hwnd)
}

// drawButton draws a custom button in the ListView
func drawButton(dis *DRAWITEMSTRUCT) {
	// 计算圆角矩形区域
	left := int(dis.RcItem.Left + 2)
	top := int(dis.RcItem.Top + 2)
	right := int(dis.RcItem.Right - 2)
	bottom := int(dis.RcItem.Bottom - 2)
	height := bottom - top

	// 创建画笔和画刷
	backgroundBrush, _, _ := procCreateSolidBrush.Call(0x00FFD700) // 金色背景
	defer procDeleteObject.Call(backgroundBrush)

	borderBrush, _, _ := procCreateSolidBrush.Call(0x00B8860B) // 深金色边框
	defer procDeleteObject.Call(borderBrush)

	// 选择画刷
	oldBrush, _, _ := procSelectObject.Call(uintptr(dis.HDC), backgroundBrush)
	defer procSelectObject.Call(uintptr(dis.HDC), oldBrush)

	// 选择画笔
	oldPen, _, _ := procSelectObject.Call(uintptr(dis.HDC), borderBrush)
	defer procSelectObject.Call(uintptr(dis.HDC), oldPen)

	// 绘制圆角矩形
	procRoundRect.Call(
		uintptr(dis.HDC),
		uintptr(left),
		uintptr(top),
		uintptr(right),
		uintptr(bottom),
		uintptr(height/2), // 圆角宽度
		uintptr(height/2)) // 圆角高度

	// 恢复默认画笔和画刷
	defaultBrush, _, _ := procGetStockObject.Call(NULL_BRUSH)
	procSelectObject.Call(uintptr(dis.HDC), defaultBrush)
	procSelectObject.Call(uintptr(dis.HDC), oldPen)

	// 设置文本颜色和背景模式
	procSetTextColor.Call(uintptr(dis.HDC), 0x00000000) // 黑色文字
	procSetBkMode.Call(uintptr(dis.HDC), TRANSPARENT)

	// 创建字体
	font, _, _ := procCreateFontW.Call(
		14, 0, 0, 0, 600, 0, 0, 0, 0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16Ptr("Microsoft YaHei"))))
	defer procDeleteObject.Call(font)

	// 选择字体
	oldFont, _, _ := procSelectObject.Call(uintptr(dis.HDC), font)
	defer procSelectObject.Call(uintptr(dis.HDC), oldFont)

	// 绘制"下载"文本
	text := utf16Ptr("下载")
	rect := dis.RcItem
	rect.Left += 4
	rect.Top += 2
	rect.Right -= 4
	rect.Bottom -= 2
	procDrawTextW.Call(uintptr(dis.HDC),
		uintptr(unsafe.Pointer(text)), uintptr(0xFFFFFFFF),
		uintptr(unsafe.Pointer(&rect)),
		0x00000001|0x00000004|0x00000200) // DT_CENTER | DT_VCENTER | DT_SINGLELINE
}
