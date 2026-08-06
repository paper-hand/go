package paperhand

// API endpoint paths. Keeping these as constants in one place avoids scattering
// path string literals across the SDK and makes it easy to see, at a glance,
// every route the client talks to.
const (
	// VM instance lifecycle routes.
	routeVMCreate    = "/vm/create-instance"
	routeVMExec      = "/vm/execute-command"
	routeVMPause     = "/vm/pause-instance"
	routeVMTerminate = "/vm/terminate-instance"

	// Shelves routes.
	routeShelvesCreate = "/shelf"
	// routeShelfGet is the base path for fetching a single shelf; the id or
	// slug is appended as the trailing path segment (e.g. "/shelf/my-reports").
	routeShelfGet = "/shelf"
)
