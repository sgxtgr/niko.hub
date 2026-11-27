package kim

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"strings"
	"unicode"

	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/exam"

	"github.com/google/uuid"
)

const MaxPackageBytes = 2_000_000
const maxJSONBytes = 3_000_000

type ObjectReader interface {
	Get(ctx context.Context, version domain.TestVersion) (io.ReadCloser, error)
}

type Reader struct{ objects ObjectReader }

func NewReader(objects ObjectReader) *Reader { return &Reader{objects: objects} }

func (r *Reader) Grading(ctx context.Context, version domain.TestVersion) (exam.KIM, error) {
	body, err := r.objects.Get(ctx, version)
	if err != nil {
		return exam.KIM{}, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, maxJSONBytes+1))
	if err != nil {
		return exam.KIM{}, err
	}
	if len(raw) > maxJSONBytes {
		return exam.KIM{}, errors.New("KIM manifest exceeds the encoded size limit")
	}
	return exam.LoadKIM(raw)
}

// Question deliberately contains only fields that can be sent to a student.
type Question struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Prompt     string   `json:"prompt"`
	Topic      string   `json:"topic"`
	MaxScore   int      `json:"maxScore"`
	AssetPaths []string `json:"assetPaths,omitempty"`
}

type asset struct {
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	Data        string `json:"data"`
}

type manifest struct {
	Questions []Question `json:"questions"`
	Assets    []asset    `json:"assets"`
}

type AssetLink struct {
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	URL         string `json:"url"`
}

type TestView struct {
	ID        uuid.UUID   `json:"id"`
	VersionID uuid.UUID   `json:"versionId"`
	Title     string      `json:"title"`
	Questions []Question  `json:"questions"`
	Assets    []AssetLink `json:"assets,omitempty"`
}

func (r *Reader) read(ctx context.Context, version domain.TestVersion) (manifest, error) {
	body, err := r.objects.Get(ctx, version)
	if err != nil {
		return manifest{}, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, maxJSONBytes+1))
	if err != nil {
		return manifest{}, err
	}
	if len(raw) > maxJSONBytes {
		return manifest{}, errors.New("KIM manifest exceeds the encoded size limit")
	}
	var doc manifest
	if err := json.Unmarshal(raw, &doc); err != nil {
		return manifest{}, fmt.Errorf("decode KIM manifest: %w", err)
	}
	if len(doc.Questions) == 0 {
		return manifest{}, errors.New("KIM manifest does not contain questions")
	}
	return doc, nil
}

func (r *Reader) Test(ctx context.Context, version domain.TestVersion) (TestView, error) {
	doc, err := r.read(ctx, version)
	if err != nil {
		return TestView{}, err
	}
	view := TestView{ID: version.TestID, VersionID: version.VersionID, Title: version.Title, Questions: doc.Questions}
	public := doc.publicAssets()
	for _, item := range doc.Assets {
		if _, ok := public[item.Path]; ok {
			view.Assets = append(view.Assets, AssetLink{
				Path: item.Path, ContentType: mediaType(item.ContentType),
				URL: "/api/v1/tests/" + version.TestID.String() + "/versions/" + version.VersionID.String() + "/assets/" + url.PathEscape(item.Path),
			})
			delete(public, item.Path)
		}
	}
	return view, nil
}

func (r *Reader) Asset(ctx context.Context, version domain.TestVersion, name string) ([]byte, string, error) {
	if !ValidAssetPath(name) {
		return nil, "", domain.ErrInvalidInput
	}
	doc, err := r.read(ctx, version)
	if err != nil {
		return nil, "", err
	}
	item, ok := doc.publicAssets()[name]
	if !ok {
		return nil, "", domain.ErrNotFound
	}
	data, err := base64.StdEncoding.Strict().DecodeString(item.Data)
	if err != nil {
		return nil, "", fmt.Errorf("decode media asset: %w", err)
	}
	if len(data) > MaxPackageBytes {
		return nil, "", errors.New("media asset exceeds the size limit")
	}
	return data, mediaType(item.ContentType), nil
}

func (m manifest) publicAssets() map[string]asset {
	defined := make(map[string]asset, len(m.Assets))
	for _, item := range m.Assets {
		if ValidAssetPath(item.Path) {
			if _, exists := defined[item.Path]; !exists {
				defined[item.Path] = item
			}
		}
	}
	public := make(map[string]asset)
	for i, question := range m.Questions {
		m.Questions[i].AssetPaths = nil
		for _, name := range question.AssetPaths {
			if item, ok := defined[name]; ok {
				public[name] = item
				m.Questions[i].AssetPaths = append(m.Questions[i].AssetPaths, name)
			}
		}
	}
	return public
}

func ValidAssetPath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:%") &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

func mediaType(declared string) string {
	switch declared {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/svg+xml", "application/pdf":
		return declared
	default:
		return "application/octet-stream"
	}
}
