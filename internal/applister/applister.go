package applister

// App is a discoverable, launchable application on the host machine. ID is
// the resolved launch target (e.g. a .desktop entry's Exec= with field
// codes stripped) — it's what a launch_app command's Target maps to when
// dispatched through the WS "execute" handler. Icon is currently unused
// (always empty) but kept in the wire shape for the RN client.
type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon,omitempty"`
}

// AppLister discovers applications installed on the host (e.g. scanning
// .desktop entries on Linux via LinuxAppLister). Used by the WS
// "list_apps" handler; the interface exists separately so ws.Server can be
// constructed and tested against a fake.
type AppLister interface {
	List() ([]App, error)
}
