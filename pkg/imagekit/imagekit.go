package imagekit

import (
	"context"
	"mime/multipart"
	"os"

	"github.com/imagekit-developer/imagekit-go/v2"
	"github.com/imagekit-developer/imagekit-go/v2/option"
)

type ImageKitService struct {
	Client *imagekit.Client
}

func NewImageKitService() *ImageKitService {
	client := imagekit.NewClient(
		option.WithPrivateKey(os.Getenv("IMAGEKIT_PRIVATE_KEY")),
	)

	return  &ImageKitService{
		Client: &client,
	}
}

func (s *ImageKitService) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, fileName string, folder string) (string, error) {
	src, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	params := imagekit.FileUploadParams{
		File: src,
		FileName: fileName,
		Folder: imagekit.String(folder),
		UseUniqueFileName: imagekit.Bool(true),
	}

	resp, err := s.Client.Files.Upload(ctx, params)
	if err != nil {
		return "", err
	}

	return resp.URL, nil
}

func (s *ImageKitService) DeleteFile(ctx context.Context, fileId string) error {
	err := s.Client.Files.Delete(ctx, fileId)
	return err
}