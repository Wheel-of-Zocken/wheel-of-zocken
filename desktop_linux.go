package main

import (
	"context"
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Nix keeps GTK settings outside the normal system data directories.
var gtkSchemaDir string

// Load the system WebKit at runtime so headless use stays dependency-free.
func desktopWindow(ctx context.Context, title, address string) error {
	if gtkSchemaDir != "" {
		data := os.Getenv("XDG_DATA_DIRS")
		if data == "" {
			data = "/usr/local/share:/usr/share"
		}
		_ = os.Setenv("XDG_DATA_DIRS", gtkSchemaDir+":"+data)
	}
	lib, err := purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	var setProgram, setAppName func(string)
	var initGTK func(uintptr, uintptr) int32
	var defaultScreen func() uintptr
	var resolution func(uintptr) float64
	var setResolution func(uintptr, float64)
	var windowNew func(int32) uintptr
	var move func(uintptr, int32, int32)
	var position, size func(uintptr, *int32, *int32)
	var fullscreen, unfullscreen func(uintptr)
	var keyval func(uintptr, *uint32) int32
	var createDialog func(string, uintptr, int32, uintptr, uintptr) uintptr
	var runDialog func(uintptr) int32
	var filename func(uintptr) *byte
	var free func(*byte)
	var setTitle func(uintptr, string)
	var setSize func(uintptr, int32, int32)
	var loaderNew func() uintptr
	var loaderWrite func(uintptr, unsafe.Pointer, uintptr, uintptr) int32
	var loaderClose func(uintptr, uintptr) int32
	var pixbuf func(uintptr) uintptr
	var setIcon func(uintptr, uintptr)
	var unref func(uintptr)
	var createView func() uintptr
	var add func(uintptr, uintptr)
	var connect func(uintptr, string, uintptr, uintptr, uintptr, int32) uintptr
	var load func(uintptr, string)
	var show, hide, present func(uintptr)
	var run, quit func()
	var idle func(uintptr, uintptr) uint32
	for name, target := range map[string]any{
		"gtk_window_move": &move, "gtk_window_get_position": &position, "gtk_window_get_size": &size,
		"gtk_window_fullscreen": &fullscreen, "gtk_window_unfullscreen": &unfullscreen, "gdk_event_get_keyval": &keyval,
		"gtk_file_chooser_native_new": &createDialog, "gtk_native_dialog_run": &runDialog, "gtk_file_chooser_get_filename": &filename, "g_free": &free,
		"g_set_prgname": &setProgram, "g_set_application_name": &setAppName,
		"gdk_screen_get_default":       &defaultScreen,
		"gdk_screen_get_resolution":    &resolution,
		"gdk_screen_set_resolution":    &setResolution,
		"gdk_pixbuf_loader_new":        &loaderNew,
		"gdk_pixbuf_loader_write":      &loaderWrite,
		"gdk_pixbuf_loader_close":      &loaderClose,
		"gdk_pixbuf_loader_get_pixbuf": &pixbuf,
		"gtk_window_set_icon":          &setIcon,
		"g_object_unref":               &unref,
		"gtk_init_check":               &initGTK, "gtk_window_new": &windowNew, "gtk_window_set_title": &setTitle,
		"gtk_window_set_default_size": &setSize, "webkit_web_view_new": &createView,
		"gtk_container_add": &add, "g_signal_connect_data": &connect, "webkit_web_view_load_uri": &load,
		"gtk_widget_hide": &hide, "gtk_window_present": &present,
		"gtk_widget_show_all": &show, "gtk_main": &run, "gtk_main_quit": &quit, "g_idle_add": &idle,
	} {
		purego.RegisterLibFunc(target, lib, name)
	}
	setProgram("zockrad")
	setAppName(windowTitle)
	if initGTK(0, 0) == 0 {
		return errors.New("Keine grafische Sitzung")
	}
	// GTK can report -1 (unset) on Wayland. WebKitGTK then computes a
	// negative devicePixelRatio. Keep any DPI supplied by the desktop.
	if screen := defaultScreen(); screen != 0 && resolution(screen) <= 0 {
		setResolution(screen, 96)
	}
	window := windowNew(0)
	setTitle(window, title)
	b := windowBounds()
	setSize(window, b.Width, b.Height)
	if address != stageURL && (b.X != 0 || b.Y != 0) {
		move(window, b.X, b.Y)
	}
	// Use the embedded PNG even on systems without the optional SVG loader.
	loader := loaderNew()
	loaderWrite(loader, unsafe.Pointer(&trayPNG[0]), uintptr(len(trayPNG)), 0)
	if loaderClose(loader, 0) != 0 {
		setIcon(window, pixbuf(loader))
	}
	unref(loader)
	view := createView()
	add(window, view)
	connect(window, "destroy", purego.NewCallback(func(_ uintptr, _ uintptr) { quit() }), 0, 0, 0)
	if address == stageURL {
		full := true
		fullscreen(window)
		connect(window, "key-press-event", purego.NewCallback(func(_, event, _ uintptr) int32 {
			var key uint32
			keyval(event, &key)
			if key == 0xffc8 || key == 0xff1b && full {
				full = !full
				if full {
					fullscreen(window)
				} else {
					unfullscreen(window)
				}
				return 1
			}
			return 0
		}), 0, 0, 0)
	} else {
		// GTK aborts when its file chooser schema is absent, even on cancellation.
		var source func() uintptr
		var lookup func(uintptr, string, int32) uintptr
		var release func(uintptr)
		purego.RegisterLibFunc(&source, lib, "g_settings_schema_source_get_default")
		purego.RegisterLibFunc(&lookup, lib, "g_settings_schema_source_lookup")
		purego.RegisterLibFunc(&release, lib, "g_settings_schema_unref")
		if s := source(); s != 0 {
			if schema := lookup(s, "org.gtk.Settings.FileChooser", 1); schema != 0 {
				release(schema)
				chooserReady.Store(true)
				defer chooserReady.Store(false)
			}
		}
		pending := make(chan dialogRequest, 1)
		finished := make(chan struct{}, 1)
		dialog := purego.NewCallback(func(_ uintptr) int32 {
			req := <-pending
			mode := int32(0)
			if req.folder {
				mode = 2
			}
			d := createDialog(windowTitle, window, mode, 0, 0)
			path := ""
			if runDialog(d) == -3 {
				if p := filename(d); p != nil {
					path = unix.BytePtrToString(p)
					free(p)
				}
			}
			unref(d)
			req.result <- path
			finished <- struct{}{}
			return 0
		})
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case req := <-chooser:
					pending <- req
					idle(dialog, 0)
					select {
					case <-ctx.Done():
						return
					case <-finished:
					}
				}
			}
		}()
		connect(window, "configure-event", purego.NewCallback(func(_, _, _ uintptr) int32 {
			position(window, &b.X, &b.Y)
			size(window, &b.Width, &b.Height)
			return 0
		}), 0, 0, 0)
		defer func() { rememberBounds(b) }()

		var hidden atomic.Bool
		// Reuse callbacks. purego callback slots live for the process lifetime.
		restore := purego.NewCallback(func(_ uintptr) int32 {
			hidden.Store(false)
			present(window)
			return 0
		})
		exit := purego.NewCallback(func(_ uintptr) int32 { quit(); return 0 })
		available, cleanup := linuxTray(ctx, &hidden, func() { idle(restore, 0) }, func() { idle(exit, 0) })
		defer cleanup()
		connect(window, "delete-event", purego.NewCallback(func(_, _, _ uintptr) int32 {
			if !available() {
				return 0
			}
			hidden.Store(true)
			hide(window)
			return 1
		}), 0, 0, 0)
	}
	load(view, address)
	show(window)
	stop := context.AfterFunc(ctx, func() {
		idle(purego.NewCallback(func(_ uintptr) int32 { quit(); return 0 }), 0)
	})
	defer stop()
	run()
	return nil
}
