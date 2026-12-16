//go:build linux || windows

package main

import (
	"context"

	"fyne.io/systray"
)

// The toolkit owns the UI loop. Both actions must dispatch onto its thread.
func trayMenu(ctx context.Context, icon []byte, show, exit func()) {
	systray.SetOnTapped(show)
	systray.SetIcon(icon)
	systray.SetTitle(windowTitle)
	systray.SetTooltip(windowTitle)
	open := systray.AddMenuItem("Öffnen", windowTitle)
	systray.AddSeparator()
	quit := systray.AddMenuItem("Beenden", "Wheel of Zocken beenden")
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-open.ClickedCh:
				show()
			case <-quit.ClickedCh:
				exit()
				return
			}
		}
	}()
}
