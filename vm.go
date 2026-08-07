package paperhand

import (
	"context"
	"encoding/json"
)

// Region is a Paperhand VM region. Mirrors the API's vmRegions.
type Region string

const (
	RegionUSEast        Region = "us-east"
	RegionUSWest        Region = "us-west"
	RegionAPAC          Region = "apac"
	RegionEWEast        Region = "eu-west"
	RegionEUCentral     Region = "eu-central"
	RegionHongKong      Region = "hong-kong"
	RegionAfricaSouth   Region = "africa-south"
	RegionMainlandChina Region = "mainland-china"
)

// Regions is the full set of valid VM regions.
var Regions = []Region{
	RegionUSEast,
	RegionUSWest,
	RegionAPAC,
	RegionEWEast,
	RegionEUCentral,
	RegionHongKong,
	RegionAfricaSouth,
	RegionMainlandChina,
}

// ShelfBinding binds a shelf to a VM at creation time. Reference an existing
// shelf by ID or by Slug; a slug can optionally be created on the fly. The
// caller must be able to access the shelf or VM creation fails. Newly created
// shelves are private by default.
type ShelfBinding struct {
	// ID of an existing shelf. VM creation fails if the caller can't access it.
	ID string `json:"id,omitempty"`
	// Slug of a shelf. The same access rules as ID apply.
	Slug string `json:"slug,omitempty"`
	// CreateIfSlugNotExist creates the shelf when the slug doesn't exist
	// (private by default). Only meaningful alongside Slug.
	CreateIfSlugNotExist bool `json:"createIfSlugNotExist,omitempty"`
	// ErrOnCreateDuplicate fails creation if a shelf with this slug already
	// exists. Defaults to false, in which case a unique suffix is appended.
	ErrOnCreateDuplicate bool `json:"errOnCreateDuplicate,omitempty"`
}

// Config describes the desired VM specification passed to VMsService.Create.
type Config struct {
	// VCPU is the number of virtual CPUs.
	VCPU int `json:"vCPU"`
	// Memory is the amount of RAM, e.g. "8GB".
	Memory string `json:"memory"`
	// Storage is the disk size, e.g. "4GB". Defaults to "4GB" in Create.
	Storage string `json:"storage"`
	// Type is the platform/architecture, e.g. "linux/amd64". Defaults to
	// "linux/amd64" in Create.
	Type string `json:"type"`
	// Region is the optional target region.
	Region Region `json:"region,omitempty"`
	// IdleTimeout is the optional idle timeout, in seconds, after which the
	// instance is paused.
	IdleTimeout int `json:"idleTimeout,omitempty"`
	// Description is an optional human-readable description.
	Description string `json:"description,omitempty"`

	// Shelves to bind to the VM on creation. Each entry references a shelf by
	// ID or Slug (see ShelfBinding). Omitted from the request when empty.
	Shelves []ShelfBinding `json:"shelves,omitempty"`

	// Template selects a prebuilt image (e.g. "node-22").
	//
	// TODO: not supported by the API yet, so it is intentionally not
	// serialized. Wire this up once /vm/create-instance accepts a template.
	Template string `json:"-"`
}

// VMsService provides access to VM-related API operations. Access it via
// Client.VMs.
type VMsService struct {
	client *Client
}

// Create provisions a new VM instance from the given Config and returns a VM
// handle for further operations. Empty Storage and Type fields default to
// "4GB" and "linux/amd64" respectively.
func (s *VMsService) Create(cfg Config) (*VM, error) {
	if cfg.Storage == "" {
		cfg.Storage = "4GB"
	}
	if cfg.Type == "" {
		cfg.Type = "linux/amd64"
	}

	var resp struct {
		InstanceID string `json:"instanceId"`
	}
	if err := s.client.do(context.Background(), routeVMCreate, cfg, &resp); err != nil {
		return nil, err
	}

	return &VM{ID: resp.InstanceID, client: s.client}, nil
}

// VM is a handle to a provisioned VM instance. Obtain one from
// VMsService.Create.
type VM struct {
	// ID is the unique instance identifier.
	ID string

	client *Client
}

// ExecConfig configures a command execution on a VM.
type ExecConfig struct {
	// Command is the shell command to run, e.g. "npm test".
	Command string `json:"command"`
}

// ExecResult holds the outcome of a command executed on a VM.
type ExecResult struct {
	// Stdout is the standard output of the command (empty if absent).
	Stdout string `json:"stdout"`
	// Stderr is the standard error of the command (empty if absent).
	Stderr string `json:"stderr"`
	// Instance is the raw instance object returned by the API.
	Instance json.RawMessage `json:"instance"`
}

// execRequest is the wire payload for routeVMExec.
type execRequest struct {
	InstanceID string `json:"instanceId"`
	Command    string `json:"command"`
}

// instanceRequest is the wire payload for the pause/terminate endpoints.
type instanceRequest struct {
	InstanceID string `json:"instanceId"`
}

// Exec runs a command inside the VM and returns its result.
func (vm *VM) Exec(cfg ExecConfig) (*ExecResult, error) {
	req := execRequest{InstanceID: vm.ID, Command: cfg.Command}

	var result ExecResult
	if err := vm.client.do(context.Background(), routeVMExec, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Pause pauses the VM instance. A paused instance can be resumed later.
func (vm *VM) Pause() error {
	req := instanceRequest{InstanceID: vm.ID}
	return vm.client.do(context.Background(), routeVMPause, req, nil)
}

// Destroy terminates the VM instance, releasing its resources. It is safe to
// use with defer immediately after Create.
func (vm *VM) Destroy() error {
	req := instanceRequest{InstanceID: vm.ID}
	return vm.client.do(context.Background(), routeVMTerminate, req, nil)
}
