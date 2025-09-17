package utils

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"os"

	storage "github.com/supabase-community/storage-go"
)

var SupabaseStorage *storage.Client

func InitSupabaseStorage() {
	url := os.Getenv("SUPABASE_URL")
	key := os.Getenv("SUPABASE_SERVICE_KEY")

	SupabaseStorage = storage.NewClient(url+"/storage/v1", key, nil)
}

func UploadFileToSupabase(file *multipart.FileHeader, bucketName, path string) (string, error) {
	fmt.Println("Uploading to Supabase...")
	fmt.Println("Bucket:", bucketName)
	fmt.Println("Path:", path)
	fmt.Println("Supabase URL:", os.Getenv("SUPABASE_URL"))

	openedFile, err := file.Open()
	if err != nil {
		return "", err
	}
	defer openedFile.Close()

	fileBytes, err := io.ReadAll(openedFile)
	if err != nil {
		return "", err
	}

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream" 
	}

	_, err = SupabaseStorage.UploadOrUpdateFile(
		bucketName,
		path,
		bytes.NewReader(fileBytes),
		false,
		storage.FileOptions{
			ContentType: &contentType,
		},
	)
	if err != nil {
		fmt.Println("Supabase upload error:", err)
		return "", err
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", os.Getenv("SUPABASE_URL"), bucketName, path)
	return publicURL, nil
}
