package kim

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"niko-hub/core-service/internal/domain"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestMinIOReadsExactObjectVersion(t *testing.T) {
	client, err := minio.New("minio.example.test", &minio.Options{
		Creds:  credentials.NewStaticV4("local-test-key", "local-test-secret", ""),
		Region: "us-east-1",
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if request.URL.Path != "/synthetic-kim/pack.json" ||
				request.URL.Query().Get("versionId") != "immutable-v1" ||
				!strings.HasPrefix(request.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
				t.Errorf("unexpected S3 request: %s %s", request.Method, request.URL)
			}
			const fixture = "[]"
			body := fixture
			if request.Method == http.MethodHead {
				body = ""
			}
			return &http.Response{
				StatusCode: http.StatusOK, Request: request, ContentLength: int64(len(fixture)),
				Header: http.Header{
					"Content-Length": {"2"},
					"Content-Type":   {"application/json"},
					"Last-Modified":  {"Tue, 01 Dec 2020 20:00:00 GMT"},
				},
				Body: io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	source := &MinIO{client: client, bucket: "synthetic-kim"}
	body, err := source.Get(context.Background(), domain.TestVersion{
		Bucket: "synthetic-kim", ObjectKey: "pack.json", ObjectVersionID: "immutable-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil || string(data) != "[]" {
		t.Fatalf("read object = %q, %v", data, err)
	}
}
