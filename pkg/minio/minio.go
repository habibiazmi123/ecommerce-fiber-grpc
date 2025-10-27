package minio

import (
	"context"
	"fmt"
	"mime/multipart"
	"path"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type MyMinio struct {
	Client     *minio.Client
	BucketName string
}

func NewMyMinio() *MyMinio {
	endpoint := viper.GetString("MINIO_ENDPOINT")
	accessKey := viper.GetString("MINIO_ACCESS_KEY")
	secretKey := viper.GetString("MINIO_SECRET_KEY")
	useSSL := viper.GetBool("MINIO_USE_SSL")
	bucketName := viper.GetString("MINIO_BUCKET_NAME")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		logger.Error("Failed to connect minio: ", zap.Error(err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		logger.Error("Failed to check bucket: ", zap.Error(err))
	}
	if !exists {
		err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			logger.Error("Failed to create bucket: ", zap.Error(err))
		} else {
			logger.Info("✅ Bucket created:", zap.String("bucket", bucketName))

			publicPolicy := fmt.Sprintf(`{
				"Version": "2012-10-17",
				"Statement": [{
					"Action": ["s3:GetObject"],
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Resource": ["arn:aws:s3:::%s/*"]
				}]
			}`, bucketName)

			if err := client.SetBucketPolicy(ctx, bucketName, publicPolicy); err != nil {
				logger.Error("Failed to set public bucket policy: ", zap.Error(err))
			} else {
				logger.Info("🌐 Public bucket policy applied", zap.String("bucket", bucketName))
			}
		}
	}

	return &MyMinio{
		Client:     client,
		BucketName: bucketName,
	}
}

func (m *MyMinio) UploadToMinio(file multipart.File, fileHeader *multipart.FileHeader, objectName string, subDir string) (string, error) {
	if m.Client == nil {
		logger.Error("Minio not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fileName := m.generateUniqueFilename(objectName)
	objectPath := path.Join(subDir, fileName)

	_, err := m.Client.PutObject(ctx, m.BucketName, objectPath, file, fileHeader.Size, minio.PutObjectOptions{
		ContentType: fileHeader.Header.Get("Content-Type"),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return objectPath, nil
}

func (m *MyMinio) GetPublicURL(objectPath string) string {
	return fmt.Sprintf("%s/%s/%s", viper.GetString("MINIO_PUBLIC_URL"), m.BucketName, objectPath)
}

func (m *MyMinio) DeleteFile(objectPath string) error {
	if m.Client == nil {
		logger.Error("Minio not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := m.Client.RemoveObject(ctx, m.BucketName, objectPath, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("Failed to delete file: %s", err)
	}

	return nil
}

func (m *MyMinio) generateUniqueFilename(original string) string {
	ext := filepath.Ext(original)
	timestamp := time.Now().UnixNano()
	randomStr := uuid.New().String()[:8]
	return fmt.Sprintf("%d_%s%s", timestamp, randomStr, ext)
}
