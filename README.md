# Paperhand Go SDK

The official Go SDK for [Paperhand](https://paperhand.io) — provision ephemeral
VMs from your Go programs.

## Install

```sh
go get github.com/paper-hand/go
```

Requires Go 1.21+. No external dependencies (standard library only).

## Quickstart

```go
package main

import (
	"fmt"
	"os"

	paperhand "github.com/paper-hand/go"
)

func main() {
	ph := paperhand.NewClient(os.Getenv("PAPERHAND_API_KEY"))

	vm, _ := ph.VMs.Create(paperhand.Config{
		VCPU:   4,
		Memory: "8GB",
		Region: paperhand.RegionUSEast,
	})
	defer vm.Destroy()

	test, _ := vm.Exec(paperhand.ExecConfig{Command: "npm test"})
	fmt.Println(test.Stdout)

	templates, _ := ph.Templates.List()
	fmt.Println(templates)
}
```

## Getting an API key

1. Open the **Paperhand dashboard**.
2. Go to **Workspace settings**.
3. Select the **API keys** tab.
4. Click **Generate key**.

API keys are prefixed with `ph_`. Export the key so the SDK can pick it up
automatically:

```sh
export PAPERHAND_API_KEY="ph_..."
```

`NewClient("")` falls back to the `PAPERHAND_API_KEY` environment variable when
no key is passed explicitly.

## Configuration

`NewClient` accepts functional options:

```go
ph := paperhand.NewClient(
	os.Getenv("PAPERHAND_API_KEY"),
	paperhand.WithBaseURL("https://api.staging.paperhand.io"),
	paperhand.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
)
```

- `WithBaseURL(string)` — override the API base URL (default
  `https://api.paperhand.io`).
- `WithHTTPClient(*http.Client)` — supply a custom HTTP client.

## API

- `NewClient(apiKey string, opts ...Option) *Client`
- `Client.VMs.Create(Config) (*VM, error)`
- `VM.Exec(ExecConfig) (*ExecResult, error)`
- `VM.Pause() error`
- `VM.Destroy() error`
- `Client.Templates.List() ([]Template, error)`

Non-2xx API responses are returned as `*paperhand.Error`, which carries the
HTTP `Status` and parsed `Message`.

## Regions

`Config.Region` is a typed `paperhand.Region`. Use one of the exported
constants (the full set is available as `paperhand.Regions`):

`RegionUSEast`, `RegionUSWest`, `RegionAPAC`, `RegionEWEast`, `RegionEUCentral`,
`RegionHongKong`, `RegionAfricaSouth`, `RegionMainlandChina`.
