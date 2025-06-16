package hub

import "context"

// MediaItem represents a single photo or video asset.
type MediaItem struct {
	ID       string
	Path     string
	Type     string            // e.g., "image/jpeg", "video/mp4"
	Tags     []string          // Used for the CMD+K filtering
	Metadata map[string]string // Holds EXIF and CDN telemetry
}

// MediaStorage defines the behavior for fetching assets.
// This allows us to swap between local disk and cloud storage.
type MediaStorage interface {
	List(ctx context.Context) ([]MediaItem, error)
	Get(ctx context.Context, id string) (MediaItem, error)
	Search(ctx context.Context, query string) ([]MediaItem, error)
}

// MetadataExtractor defines how we pull technical data from files.
type MetadataExtractor interface {
	Extract(ctx context.Context, path string) (map[string]string, error)
}
