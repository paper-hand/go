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
)
