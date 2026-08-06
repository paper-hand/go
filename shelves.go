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
