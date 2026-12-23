// Package tray shows nook's icon in the notification area and opens its menu.
package tray

import (
	"log"
	"unicode/utf16"

	"nook/internal/glassmenu"
	"nook/internal/win"
)

const (
	// iconID tells windows which tray icon a message is about; nook has one.
	iconID = 1
	// callbackMsg is what windows sends the hidden window for clicks on the icon.
	callbackMsg = win.WmApp + 1
	// iconResource is the icon group name from winres.json.
	iconResource = "APP"
	// symbols in segoe fluent icons.
	addGlyph   = "\uE710"
	startGlyph = "\uE770"
	powerGlyph = "\uE7E8"
)

// Actions are what the menu of the icon does.
type Actions struct {
	NewStack        func()
	Autostart       func() bool // reports whether windows starts nook
	ToggleAutostart func()
	Quit            func()
}

// Tray is the icon in the notification area.
type Tray struct {
	hwnd           uintptr
	instance       uintptr
	tip            string
	taskbarCreated uint32
	icon           uintptr
	menu           *glassmenu.Menu
}

// New prepares the tray icon for the hidden window; Add shows it.
func New(hwnd, instance uintptr, tip string, do Actions) (*Tray, error) {
	msg, err := win.RegisterWindowMessage("TaskbarCreated")
	if err != nil {
		return nil, err
	}
	menu := glassmenu.New(instance, tip,
		glassmenu.Item{Glyph: addGlyph, Text: "New stack", Run: do.NewStack},
		glassmenu.Item{Glyph: startGlyph, Text: "Start with Windows", Run: do.ToggleAutostart, On: do.Autostart},
		glassmenu.Item{Glyph: powerGlyph, Text: "Quit", Line: true, Run: do.Quit})
	return &Tray{hwnd: hwnd, instance: instance, tip: tip, taskbarCreated: msg, menu: menu}, nil
}

// Add loads the icon and puts it into the notification area.
func (t *Tray) Add() error {
	if err := t.loadIcon(); err != nil {
		return err
	}
	data := t.data(win.NifMessage | win.NifIcon | win.NifTip | win.NifShowTip)
	if err := win.ShellNotifyIcon(win.NimAdd, &data); err != nil {
		return err
	}
	data.Version = win.NotifyIconVersion4
	return win.ShellNotifyIcon(win.NimSetVersion, &data)
}

// Remove takes the icon out of the notification area and frees it.
func (t *Tray) Remove() {
	data := t.data(0)
	if err := win.ShellNotifyIcon(win.NimDelete, &data); err != nil {
		log.Printf("tray remove: %v", err)
	}
	if t.icon != 0 {
		win.DestroyIcon(t.icon)
		t.icon = 0
	}
}

// Handle processes messages about the tray and reports whether it did.
func (t *Tray) Handle(msg uint32, wParam, lParam uintptr) bool {
	switch msg {
	case callbackMsg:
		switch event := uint32(lParam & 0xFFFF); event {
		case win.WmContextMenu, win.NinSelect, win.NinKeySelect:
			t.menu.Toggle(win.Point{X: int32(int16(wParam & 0xFFFF)), Y: int32(int16(wParam >> 16 & 0xFFFF))}, event == win.NinKeySelect)
		}
		return true
	case t.taskbarCreated:
		// explorer restarted and lost all tray icons.
		if err := t.Add(); err != nil {
			log.Printf("tray re-add: %v", err)
		}
		return true
	case win.WmDpiChanged, win.WmDisplayChange, win.WmSettingChange:
		t.refreshIcon()
		return false
	}
	return false
}

// Notify shows text as a windows notification of the tray icon.
func (t *Tray) Notify(text string) {
	data := t.data(win.NifInfo)
	copy(data.Info[:len(data.Info)-1], utf16.Encode([]rune(text)))
	if err := win.ShellNotifyIcon(win.NimModify, &data); err != nil {
		log.Printf("tray notify: %v", err)
	}
}

// refreshIcon reloads the icon for the current dpi and swaps it in.
func (t *Tray) refreshIcon() {
	if err := t.loadIcon(); err != nil {
		log.Printf("tray icon reload: %v", err)
		return
	}
	data := t.data(win.NifIcon)
	if err := win.ShellNotifyIcon(win.NimModify, &data); err != nil {
		log.Printf("tray icon update: %v", err)
	}
}

// loadIcon replaces the current icon handle with one sized for the current dpi.
func (t *Tray) loadIcon() error {
	icon, err := win.LoadIconMetric(t.instance, iconResource, win.LimSmall)
	if err != nil {
		return err
	}
	if t.icon != 0 {
		win.DestroyIcon(t.icon)
	}
	t.icon = icon
	return nil
}

// data fills the notify icon structure with the given flags.
func (t *Tray) data(flags uint32) win.NotifyIconData {
	d := win.NotifyIconData{HWnd: t.hwnd, ID: iconID, Flags: flags, CallbackMessage: callbackMsg, Icon: t.icon}
	copy(d.Tip[:len(d.Tip)-1], utf16.Encode([]rune(t.tip)))
	return d
}
