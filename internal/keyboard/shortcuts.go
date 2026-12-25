package keyboard

import (
	"runtime"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// ShortcutModifier returns the platform's primary shortcut modifier.
func ShortcutModifier() string {
	if runtime.GOOS == "darwin" {
		return "Meta"
	}
	return "Ctrl"
}

// AddCapturedActionShortcuts is like gtkutil.AddActionShortcuts, except the
// shortcuts take precedence over the key handlers of the widget's children.
func AddCapturedActionShortcuts(widget gtk.Widgetter, shortcuts map[string]string) {
	controller := gtk.NewShortcutController()
	controller.SetPropagationPhase(gtk.PhaseCapture)

	for key, action := range shortcuts {
		trigger := gtk.NewShortcutTriggerParseString(key)
		if trigger == nil {
			panic("keyboard: invalid shortcut " + key)
		}
		controller.AddShortcut(gtk.NewShortcut(trigger, gtk.NewNamedAction(action)))
	}

	gtk.BaseWidget(widget).AddController(controller)
}

// AddTextEditingShortcuts adds macOS Command shortcuts to a text widget.
func AddTextEditingShortcuts(widget gtk.Widgetter) {
	if runtime.GOOS != "darwin" {
		return
	}

	keys := gtk.NewEventControllerKey()
	keys.SetPropagationPhase(gtk.PhaseCapture)
	keys.ConnectKeyPressed(func(keyval, _ uint, state gdk.ModifierType) bool {
		if !state.Has(gdk.MetaMask) {
			return false
		}

		switch keyval {
		case gdk.KEY_a:
			if selectable, ok := widget.(interface{ SelectRegion(int, int) }); ok {
				selectable.SelectRegion(0, -1)
				return true
			}
			if view, ok := widget.(*gtk.TextView); ok {
				start, end := view.Buffer().Bounds()
				view.Buffer().SelectRange(end, start)
				return true
			}
		case gdk.KEY_c:
			gtk.BaseWidget(widget).Emit("copy-clipboard")
			return true
		case gdk.KEY_v:
			editable, ok := widget.(interface{ Editable() bool })
			if !ok || !editable.Editable() {
				return false
			}
			gtk.BaseWidget(widget).Emit("paste-clipboard")
			return true
		case gdk.KEY_x:
			editable, ok := widget.(interface{ Editable() bool })
			if !ok || !editable.Editable() {
				return false
			}
			gtk.BaseWidget(widget).Emit("cut-clipboard")
			return true
		}

		return false
	})
	gtk.BaseWidget(widget).AddController(keys)
}
