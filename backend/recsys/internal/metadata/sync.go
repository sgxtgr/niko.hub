package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/minio/minio-go/v7"
	"io"
	"niko-hub/recsys-service/internal/repository/postgres"
	"strings"
)

// Decode only metadata; grading keys and prompts are never retained.
func Decode(r io.Reader) ([]postgres.Metadata, error) {
	raw, e := io.ReadAll(io.LimitReader(r, 3000001))
	if e != nil {
		return nil, e
	}
	if len(raw) > 3000000 {
		return nil, errors.New("manifest too large")
	}
	var doc struct {
		Area      string `json:"literacyArea"`
		Questions []struct {
			ID      string `json:"id"`
			Area    string `json:"literacyArea"`
			Topic   string `json:"topic"`
			Max     int    `json:"maxScore"`
			Grading struct {
				Max int `json:"maxScore"`
			} `json:"grading"`
		} `json:"questions"`
	}
	if e = json.Unmarshal(raw, &doc); e != nil {
		return nil, e
	}
	out := []postgres.Metadata{}
	seen := map[string]bool{}
	for _, q := range doc.Questions {
		area := q.Area
		if area == "" {
			area = doc.Area
		}
		if area == "" {
			area = "unspecified"
		}
		max := q.Max
		if max == 0 {
			max = q.Grading.Max
		}
		if strings.TrimSpace(q.ID) == "" || strings.TrimSpace(q.Topic) == "" || max <= 0 || seen[q.ID] {
			return nil, errors.New("invalid question metadata")
		}
		seen[q.ID] = true
		out = append(out, postgres.Metadata{ID: q.ID, Area: area, Topic: q.Topic, Max: max})
	}
	if len(out) == 0 {
		return nil, errors.New("empty manifest")
	}
	return out, nil
}
func Sync(ctx context.Context, r *postgres.Repository, c *minio.Client) error {
	vs, e := r.Versions(ctx)
	if e != nil {
		return e
	}
	failed := false
	for _, v := range vs {
		obj, e := c.GetObject(ctx, v.Bucket, v.Key, minio.GetObjectOptions{VersionID: v.ObjectVersion})
		if e != nil {
			failed = true
			continue
		}
		items, e := Decode(obj)
		obj.Close()
		if e != nil {
			failed = true
			continue
		}
		if e = r.SaveCatalog(ctx, v.ID, items); e != nil {
			failed = true
		}
	}
	if failed {
		return errors.New("one or more manifests unavailable or invalid")
	}
	return nil
}
