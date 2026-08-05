package paperhand

// Template describes a prebuilt VM image.
type Template struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TemplatesService provides access to VM templates. Access it via
// Client.Templates.
type TemplatesService struct {
	client *Client
}

// List returns the available VM templates.
//
// TODO: call GET /templates once available. For now this returns a static
// slice of the currently supported templates.
func (s *TemplatesService) List() ([]Template, error) {
	return []Template{
		{ID: "node-22", Name: "node-22"},
		{ID: "python-3.12", Name: "python-3.12"},
		{ID: "go-1.23", Name: "go-1.23"},
		{ID: "rust-1.82", Name: "rust-1.82"},
	}, nil
}
