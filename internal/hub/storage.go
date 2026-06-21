package hub

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/rwcarlsen/goexif/exif"
)

// LocalMediaStorage implements the MediaStorage interface for the local filesystem.
type LocalMediaStorage struct {
	RootDir string
}

func NewLocalMediaStorage(rootDir string) *LocalMediaStorage {
	return &LocalMediaStorage{RootDir: rootDir}
}

// List scans the RootDir for photos and merges data from a central metadata.json registry.
func (s *LocalMediaStorage) List(ctx context.Context) ([]MediaItem, error) {
	var items []MediaItem
	extractor := &EXIFExtractor{}

	// Load central metadata registry
	registry := make(map[string]map[string]string)
	registryPath := filepath.Join(s.RootDir, "metadata.json")
	if data, err := os.ReadFile(registryPath); err == nil {
		json.Unmarshal(data, &registry)
	}

	err := filepath.WalkDir(s.RootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		// Skip the registry file itself
		if d.Name() == "metadata.json" {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" {
			// 1. Get real EXIF from binary
			meta, _ := extractor.Extract(ctx, path)
			if meta == nil {
				meta = make(map[string]string)
			}

			// 2. Merge from central registry (Registry wins)
			if customMeta, exists := registry[d.Name()]; exists {
				for k, v := range customMeta {
					meta[k] = v
				}
			}

			items = append(items, MediaItem{
				ID:       d.Name(),
				Path:     "/assets/" + d.Name(),
				Type:     "image",
				Metadata: meta,
			})
		}
		return nil
	})

	return items, err
}

func (s *LocalMediaStorage) Get(ctx context.Context, id string) (MediaItem, error) {
	return MediaItem{ID: id, Path: "/assets/" + id}, nil
}

// GetTags returns a map of keys to their unique values for structured autocomplete.
func (s *LocalMediaStorage) GetTags(ctx context.Context) map[string][]string {
	items, err := s.List(ctx)
	if err != nil {
		return nil
	}

	tagMap := make(map[string]map[string]bool)
	for _, item := range items {
		for k, v := range item.Metadata {
			if v != "" && v != "N/A" {
				kLower := strings.ToLower(k)
				if kLower == "model" {
					kLower = "camera"
				}
				if tagMap[kLower] == nil {
					tagMap[kLower] = make(map[string]bool)
				}
				tagMap[kLower][v] = true
			}
		}
	}

	result := make(map[string][]string)
	for k, vMap := range tagMap {
		for v := range vMap {
			result[k] = append(result[k], v)
		}
	}
	return result
}

func (s *LocalMediaStorage) Search(ctx context.Context, query string) ([]MediaItem, error) {
	all, err := s.List(ctx)
	if err != nil || query == "" {
		return all, err
	}

	var filtered []MediaItem

	// Parse the query into filters (e.g., "camera:sony;iso:80;night")
	parts := strings.Split(query, ";")
	
	type filterSpec struct {
		Key   string
		Value string
	}
	var filters []filterSpec

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		partLower := strings.ToLower(part)
		
		kv := strings.SplitN(partLower, ":", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			if key == "model" {
				key = "camera"
			}
			filters = append(filters, filterSpec{Key: key, Value: strings.TrimSpace(kv[1])})
		} else {
			filters = append(filters, filterSpec{Key: "", Value: partLower})
		}
	}

	for _, item := range all {
		matchAll := true

		for _, filter := range filters {
			matchedFilter := false
			if filter.Key == "" {
				// Global match for this filter
				if strings.Contains(strings.ToLower(item.ID), filter.Value) {
					matchedFilter = true
				} else {
					for _, v := range item.Metadata {
						if strings.Contains(strings.ToLower(v), filter.Value) {
							matchedFilter = true
							break
						}
					}
				}
			} else {
				// Faceted match
				for k, v := range item.Metadata {
					kLower := strings.ToLower(k)
					if kLower == "model" {
						kLower = "camera"
					}
					if kLower == filter.Key && strings.Contains(strings.ToLower(v), filter.Value) {
						matchedFilter = true
						break
					}
				}
			}

			// Since it's an AND condition for multiple filters, if one fails, the item fails
			if !matchedFilter {
				matchAll = false
				break
			}
		}

		if matchAll {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

// EXIFExtractor handles pulling technical camera data from image files.
type EXIFExtractor struct{}

func (e *EXIFExtractor) Extract(ctx context.Context, path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return nil, err
	}

	meta := make(map[string]string)

	get := func(name exif.FieldName) string {
		tag, err := x.Get(name)
		if err != nil {
			return "N/A"
		}
		return strings.Trim(tag.String(), "\"")
	}

	meta["F_Stop"] = get(exif.FNumber)
	meta["Exposure"] = get(exif.ExposureTime)
	meta["ISO"] = get(exif.ISOSpeedRatings)
	meta["Model"] = get(exif.Model)

	return meta, nil
}

// UpdateRegistry updates a single photo's entry in the central metadata.json file.
func UpdateRegistry(assetsDir string, filename string, meta map[string]string) error {
	registryPath := filepath.Join(assetsDir, "metadata.json")
	
	// 1. Load existing registry
	registry := make(map[string]map[string]string)
	if data, err := os.ReadFile(registryPath); err == nil {
		json.Unmarshal(data, &registry)
	}

	// 2. Update or create entry
	if _, exists := registry[filename]; !exists {
		registry[filename] = make(map[string]string)
	}
	for k, v := range meta {
		registry[filename][k] = v
	}

	// 3. Save back to disk
	data, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath, data, 0644)
}
