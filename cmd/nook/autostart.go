package main

import (
	"log"

	"nook/internal/autostart"
	"nook/internal/settings"
)

const autostartText = "Nook now starts with Windows, so your stacks are there after a restart. You can turn this off in the tray menu."

// toggleAutostart is the switch in the tray menu.
func toggleAutostart() {
	set := autostart.Enable
	if autostart.On() {
		set = autostart.Disable
	}
	if err := set(); err != nil {
		log.Printf("autostart: %v", err)
		return
	}
	if err := (settings.Settings{AutostartDecided: true}).Save(); err != nil {
		log.Printf("autostart settings: %v", err)
	}
}

// startAutostart turns the start with windows on, only once and never after the user chose.
func startAutostart(notify func(text string)) {
	s, err := settings.Load()
	if err != nil {
		log.Printf("autostart settings: %v", err)
		return
	}
	if s.AutostartDecided {
		return
	}
	// saved first, else a failing save would turn it on again and again.
	s.AutostartDecided = true
	if err := s.Save(); err != nil {
		log.Printf("autostart settings: %v", err)
		return
	}
	if autostart.Exists() {
		return
	}
	if err := autostart.Enable(); err != nil {
		log.Printf("autostart: %v", err)
		return
	}
	notify(autostartText)
}
