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
	// routeShelfUpdate is the base path for changing a shelf's privacy (PATCH);
	// the id or slug is appended as the trailing path segment, like routeShelfGet.
	routeShelfUpdate = "/shelf"
	// routeShelfUpload is the base path for shelf file uploads; the id or slug
	// followed by "/upload-url" (to mint a signed URL) or "/files" (to record an
	// uploaded object) is appended, like routeShelfGet.
	routeShelfUpload = "/shelf"
)
