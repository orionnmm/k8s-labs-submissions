package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	cachedDuration = 10 * time.Minute
	imageURL       = "https://picsum.photos/1200"
)

type CacheMetadata struct {
	FetchedAt   time.Time `json:"fetched_at"`
	StaleServed bool      `json:"stale_served"`
}

type ImageCacheSvc struct {
	Dir string
	mu  sync.Mutex
}

func NewImgCacheSvc(dir string) *ImageCacheSvc {
	return &ImageCacheSvc{
		Dir: dir,
	}
}

func (c *ImageCacheSvc) GetImg() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	imagePath := filepath.Join(c.Dir, "image.png")
	metadataPath := filepath.Join(c.Dir, "metadata.json")

	if err := os.MkdirAll(c.Dir, 0755); err != nil {
		return nil, fmt.Errorf("create cache directory: %w", err)
	}

	image, imageErr := os.ReadFile(imagePath)
	metadataByptes, metadataErr := os.ReadFile(metadataPath)

	if imageErr == nil && metadataErr == nil {
		var metadata CacheMetadata

		if err := json.Unmarshal(metadataByptes, &metadata); err == nil {
			age := time.Since(metadata.FetchedAt)

			if age < cachedDuration {
				return image, nil
			}

			if !metadata.StaleServed {
				metadata.StaleServed = true

				if err := saveMetadata(metadataPath, metadata); err != nil {
					return nil, err
				}

				return image, nil
			}

		}

	}

	newImage, err := downloadImg()
	if err != nil {
		return nil, err
	}

	metadata := CacheMetadata{
		FetchedAt:   time.Now().UTC(),
		StaleServed: false,
	}

	if err := os.WriteFile(imagePath, newImage, 0644); err != nil {
		return nil, fmt.Errorf("save image: %w", err)
	}

	if err := saveMetadata(metadataPath, metadata); err != nil {
		return nil, err
	}

	return newImage, nil
}

func downloadImg() ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(imageURL)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image server returned status: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func saveMetadata(path string, metadata CacheMetadata) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
