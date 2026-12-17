//go:build linux || windows

package main

import (
	"context"
	"time"

	"fyne.io/systray"
)

// The toolkit owns the UI loop. Both actions must dispatch onto its thread.
func trayMenu(ctx context.Context, icon []byte, show, exit func()) {
	systray.SetOnTapped(show)
	systray.SetIcon(icon)
	systray.SetTitle(windowTitle)
	systray.SetTooltip(windowTitle)
	open := systray.AddMenuItem("Öffnen", windowTitle)
	downloads := systray.AddMenuItem("Downloads", "")
	settings := systray.AddMenuItem("Einstellungen", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Beenden", "Zockrad beenden")
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		last := ""
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				title := progressTitle()
				if key := title + trayText("de", "en"); key != last {
					last = key
					downloads.SetTitle(title)
					systray.SetTooltip(windowTitle + " · " + title)
					settings.SetTitle(trayText("Einstellungen", "Settings"))
					open.SetTitle(trayText("Öffnen", "Open"))
					quit.SetTitle(trayText("Beenden", "Quit"))
				}
			case <-downloads.ClickedCh:
				queueTray("downloads")
				show()
			case <-settings.ClickedCh:
				queueTray("settings")
				show()
			case <-open.ClickedCh:
				show()
			case <-quit.ClickedCh:
				exit()
				return
			}
		}
	}()
}
