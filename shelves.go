package paperhand

import (
	"context"
	"net/url"
)

// ShelfPrivacy controls who can see and access a shelf. Mirrors the API's
// shelf privacy values.
type ShelfPrivacy string

const (
	// ShelfPrivacyPrivate restricts the shelf to its owner.
	ShelfPrivacyPrivate ShelfPrivacy = "private"
	// ShelfPrivacyPublic makes the shelf visible to everyone.
	ShelfPrivacyPublic ShelfPrivacy = "public"
	// ShelfPrivacyRestricted limits the shelf to an explicit set of members.
	ShelfPrivacyRestricted ShelfPrivacy = "restricted"
)

// ShelfConfig describes the desired shelf passed to ShelvesService.Create.
type ShelfConfig struct {
	// Name is the human-readable shelf name.
	Name string `json:"name"`
	// Privacy controls visibility. Defaults to ShelfPrivacyPrivate in Create
	// when empty.
	Privacy ShelfPrivacy `json:"privacy"`
	// UserIDs is the optional set of user IDs granted access, typically
	// used with ShelfPrivacyRestricted.
	UserIDs []string `json:"userIds,omitempty"`
}

// Shelf is a handle to a created shelf. Obtain one from ShelvesService.Create.
type Shelf struct {
	// ID is the unique shelf identifier.
	ID string `json:"shelfId"`
	// Slug is the URL-friendly shelf identifier.
	Slug string `json:"slug"`
}

// ShelfPrivacyUpdate describes the desired privacy change passed to
// ShelvesService.UpdatePrivacy.
type ShelfPrivacyUpdate struct {
	// Privacy is the new visibility for the shelf.
	Privacy ShelfPrivacy `json:"privacy"`
	// UserIDs is the set of user IDs granted access. Only meaningful when
	// Privacy is ShelfPrivacyRestricted (it replaces the shelf's members);
	// omitted from the request when empty.
	UserIDs []string `json:"userIds,omitempty"`
}

// ShelfDetails is a fully-hydrated shelf returned by ShelvesService.Get.
type ShelfDetails struct {
	// ID is the unique shelf identifier.
	ID string `json:"_id"`
	// Name is the human-readable shelf name.
	Name string `json:"name"`
	// Slug is the URL-friendly shelf identifier.
	Slug string `json:"slug"`
	// Privacy controls who can see and access the shelf.
	Privacy ShelfPrivacy `json:"privacy"`
	// CreatedAt is the shelf's creation time in epoch milliseconds.
	CreatedAt int64 `json:"_creationTime"`
}

// UploadFile describes a file to upload to a shelf via
// ShelvesService.UploadFile.
type UploadFile struct {
	// Name is the human-readable file name recorded on the shelf.
	Name string
	// ContentType is the MIME type used for the storage upload and recorded on
	// the shelf. Defaults to "application/octet-stream" in UploadFile when empty.
	ContentType string
	// Data is the raw file content to upload.
	Data []byte
}

// UploadedFile is a handle to a file uploaded to a shelf. Obtain one from
// ShelvesService.UploadFile.
type UploadedFile struct {
	// FileID is the unique identifier of the recorded file.
	FileID string `json:"fileId"`
	// Key is the storage object key the file was uploaded under.
	Key string `json:"key"`
}

// ShelvesService provides access to shelf-related API operations. Access it via
// Client.Shelves.
type ShelvesService struct {
	client *Client
}

// Create creates a new shelf from the given ShelfConfig and returns a Shelf
// handle. An empty Privacy field defaults to ShelfPrivacyPrivate.
func (s *ShelvesService) Create(config ShelfConfig) (*Shelf, error) {
	if config.Privacy == "" {
		config.Privacy = ShelfPrivacyPrivate
	}

	var shelf Shelf
	if err := s.client.do(context.Background(), routeShelvesCreate, config, &shelf); err != nil {
		return nil, err
	}

	return &shelf, nil
}

// Get fetches a single shelf by its id or slug. The identifier is appended as
// the trailing path segment and URL-escaped. It returns *Error (with the
// server's message) when the shelf is not found or not visible.
func (s *ShelvesService) Get(idOrSlug string) (*ShelfDetails, error) {
	var envelope struct {
		Shelf ShelfDetails `json:"shelf"`
	}
	path := routeShelfGet + "/" + url.PathEscape(idOrSlug)
	if err := s.client.get(context.Background(), path, &envelope); err != nil {
		return nil, err
	}

	return &envelope.Shelf, nil
}

// UpdatePrivacy changes the privacy of the shelf identified by its id or slug.
// Only the shelf's owner may do this. The identifier is appended as the trailing
// path segment and URL-escaped. It returns *Error (with the server's message)
// when the shelf is not found, not visible, or the caller is not the owner.
func (s *ShelvesService) UpdatePrivacy(idOrSlug string, update ShelfPrivacyUpdate) error {
	path := routeShelfUpdate + "/" + url.PathEscape(idOrSlug)
	return s.client.patch(context.Background(), path, update, nil)
}

// UploadFile uploads a file to the shelf identified by its id or slug and
// returns an UploadedFile handle. The identifier is appended as a path segment
// and URL-escaped. An empty ContentType defaults to "application/octet-stream".
//
// It performs three steps: minting a signed storage URL, PUTting the raw bytes
// to that (absolute, unauthenticated) URL, and recording the uploaded object on
// the shelf. It returns *Error (with the server's message) when the shelf is
// not found, not visible, the caller lacks access, or the upload fails.
func (s *ShelvesService) UploadFile(idOrSlug string, file UploadFile) (*UploadedFile, error) {
	contentType := file.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	base := routeShelfUpload + "/" + url.PathEscape(idOrSlug)
	ctx := context.Background()

	// 1. Mint a signed storage URL for the object.
	var signed struct {
		Key string `json:"key"`
		URL string `json:"url"`
	}
	if err := s.client.do(ctx, base+"/upload-url", nil, &signed); err != nil {
		return nil, err
	}

	// 2. PUT the raw bytes to the absolute, unauthenticated storage URL.
	if err := s.client.putSignedURL(ctx, signed.URL, contentType, file.Data); err != nil {
		return nil, err
	}

	// 3. Record the uploaded object on the shelf.
	record := struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Size        int    `json:"size"`
		ContentType string `json:"contentType"`
	}{
		Key:         signed.Key,
		Name:        file.Name,
		Size:        len(file.Data),
		ContentType: contentType,
	}
	var uploaded UploadedFile
	if err := s.client.do(ctx, base+"/files", record, &uploaded); err != nil {
		return nil, err
	}
	uploaded.Key = signed.Key

	return &uploaded, nil
}
