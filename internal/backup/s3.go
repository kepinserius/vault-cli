package backup

import (
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

// S3Client handles backup and restore operations to AWS S3
type S3Client struct {
	BucketName string
	Region     string
	Session    *session.Session
}

// NewS3Client creates a new S3 client
func NewS3Client(bucketName, region string) (*S3Client, error) {
    if bucketName == "" {
        return nil, fmt.Errorf("bucket name is required")
    }
    if region == "" {
        return nil, fmt.Errorf("region is required")
    }
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %w", err)
	}

	return &S3Client{
		BucketName: bucketName,
		Region:     region,
		Session:    sess,
	}, nil
}

// BackupFile uploads a file to S3
func (c *S3Client) BackupFile(localFilePath, s3Key string) error {
	// Open file
	file, err := os.Open(localFilePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Create uploader
	uploader := s3manager.NewUploader(c.Session)

	// Upload file
	_, err = uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(c.BucketName),
		Key:    aws.String(s3Key),
		Body:   file,
	})
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

// RestoreFile downloads a file from S3
func (c *S3Client) RestoreFile(s3Key, localFilePath string) error {
	// Create file
	file, err := os.Create(localFilePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Create downloader
	downloader := s3manager.NewDownloader(c.Session)

	// Download file
	_, err = downloader.Download(file, &s3.GetObjectInput{
		Bucket: aws.String(c.BucketName),
		Key:    aws.String(s3Key),
	})
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	return nil
}

// ListBackups lists all backups in the S3 bucket
func (c *S3Client) ListBackups(prefix string) ([]string, error) {
	// Create S3 service client
	svc := s3.New(c.Session)

	// List objects
	resp, err := svc.ListObjectsV2(&s3.ListObjectsV2Input{
		Bucket: aws.String(c.BucketName),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	// Extract keys
	keys := make([]string, 0, len(resp.Contents))
	for _, item := range resp.Contents {
		keys = append(keys, *item.Key)
	}

	return keys, nil
}