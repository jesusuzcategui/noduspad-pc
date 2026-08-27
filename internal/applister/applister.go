package applister

// App is a discoverable, launchable application on the host machine.
type App struct {
	Name string `json:"name"`
	Exec string `json:"exec"`
}

// AppLister discovers applications installed on the host. Its real
// implementation (scanning .desktop entries on Linux, etc.) lands with the
// WS "list_apps" handler in a later task; only the interface is needed here
// so ws.Server can be constructed and tested against a fake.
type AppLister interface {
	List() ([]App, error)
}
