package paperhand_test

import (
	"fmt"
	"os"

	paperhand "github.com/paper-hand/go"
)

// Example demonstrates the full Paperhand workflow: creating a VM, running a
// command, and cleaning up.
func Example() {
	ph := paperhand.NewClient(os.Getenv("PAPERHAND_API_KEY"))

	vm, err := ph.VMs.Create(paperhand.Config{
		VCPU:   4,
		Memory: "8GB",
		Region: paperhand.RegionUSEast,
	})
	if err != nil {
		fmt.Println("create failed:", err)
		return
	}
	defer vm.Destroy()

	test, err := vm.Exec(paperhand.ExecConfig{Command: "npm test"})
	if err != nil {
		fmt.Println("exec failed:", err)
		return
	}
	fmt.Println(test.Stdout)

	templates, err := ph.Templates.List()
	if err != nil {
		fmt.Println("list failed:", err)
		return
	}
	for _, t := range templates {
		fmt.Println(t.ID)
	}
}

// ExampleClient_options shows configuring the client with functional options.
func ExampleNewClient_options() {
	ph := paperhand.NewClient(
		"ph_example_key",
		paperhand.WithBaseURL("https://api.staging.paperhand.io"),
	)
	_ = ph
}
