package s3

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
)

type S3Adapter struct {
	Endpoint string
}

func NewS3Adapter(endpoint string) *S3Adapter {
	return &S3Adapter{Endpoint: endpoint}
}

func (s *S3Adapter) UploadFile(ctx context.Context, bucket string, filename string, data []byte, contentType string) (string, error) {
	url := fmt.Sprintf("%s/%s/%s", s.Endpoint, bucket, filename)
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("s3 upload rejected with status: %d", resp.StatusCode)
	}

	return url, nil
}
