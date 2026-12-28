package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/google/uuid"
)

// MaxAssetSize is the maximum size of an uploaded asset in bytes. It is set to 10 MB.
const MaxAssetSize = 10 * 1024 * 1024

const assetCollection = "assets"

var (
	ErrUnsupportedFileType = errors.New("unsupported file type, upload a PNG, JPEG, GIF or WebP image")
	ErrEmptyFile           = errors.New("the uploaded file is empty")
	ErrFileTooLarge        = fmt.Errorf("the uploaded file is larger than %d bytes", MaxAssetSize)
)

var allowedAssetTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/gif":  true,
	"image/webp": true,
}

type AssetStorage interface {
	Put(ctx context.Context, key string, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

type AssetUpload struct {
	CompanyUUID uuid.UUID
	Collection  *string
	Filename    string
	Data        []byte
}

type AssetFile struct {
	Filename    string
	ContentType string
	Data        []byte
}

type AssetService struct {
	Repo    *repositories.AssetRepository
	Storage AssetStorage
	Logger  *slog.Logger
}

func NewAssetService(repo *repositories.AssetRepository, storage AssetStorage, logger *slog.Logger) *AssetService {
	return &AssetService{
		Repo:    repo,
		Storage: storage,
		Logger:  logger,
	}
}

func (s *AssetService) GetAssets(permissions rbac.Permissions) ([]models.Asset, error) {
	return s.Repo.GetAssets(permissions)
}

func (s *AssetService) GetAsset(permissions rbac.Permissions, id uuid.UUID) (models.Asset, error) {
	return s.Repo.GetAsset(permissions, id)
}

func (s *AssetService) GetAssetFile(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) (AssetFile, error) {
	asset, err := s.Repo.GetAsset(permissions, id)
	if err != nil {
		return AssetFile{}, err
	}
	if asset.Path == nil {
		return AssetFile{}, fmt.Errorf("asset %s has no path", asset.UUID)
	}

	data, err := s.Storage.Get(ctx, *asset.Path)
	if err != nil {
		return AssetFile{}, fmt.Errorf("get asset file: %w", err)
	}

	file := AssetFile{Filename: asset.UUID.String(), ContentType: "application/octet-stream", Data: data}
	if asset.Filename != nil {
		file.Filename = *asset.Filename
	}
	if asset.Mimetype != nil {
		file.ContentType = *asset.Mimetype
	}

	return file, nil
}

func (s *AssetService) CreateAsset(ctx context.Context, permissions rbac.Permissions, in AssetUpload) (models.Asset, error) {
	mimetype, err := detectAssetType(in.Data)
	if err != nil {
		return models.Asset{}, err
	}
	if err := s.Repo.CheckCompany(permissions, in.CompanyUUID); err != nil {
		return models.Asset{}, err
	}

	id := uuid.New()
	key := assetKey(in.CompanyUUID, id)
	if err := s.Storage.Put(ctx, key, mimetype, in.Data); err != nil {
		return models.Asset{}, fmt.Errorf("store asset: %w", err)
	}

	filename := assetFilename(in.Filename, id)
	size := int32(len(in.Data))
	asset := models.Asset{
		UUID:        id,
		Collection:  collectionOrDefault(in.Collection),
		Filename:    &filename,
		Path:        &key,
		Mimetype:    &mimetype,
		Size:        &size,
		CompanyUUID: &in.CompanyUUID,
	}
	if err := s.Repo.CreateAsset(ctx, &asset); err != nil {
		s.removeFile(ctx, key)
		return models.Asset{}, err
	}

	return s.Repo.GetAsset(permissions, id)
}

func (s *AssetService) ReplaceAsset(ctx context.Context, permissions rbac.Permissions, id uuid.UUID, in AssetUpload) (models.Asset, error) {
	asset, err := s.Repo.GetAsset(permissions, id)
	if err != nil {
		return models.Asset{}, err
	}
	if asset.CompanyUUID == nil || *asset.CompanyUUID != in.CompanyUUID {
		return models.Asset{}, ErrAssetCompanyChange
	}

	mimetype, err := detectAssetType(in.Data)
	if err != nil {
		return models.Asset{}, err
	}

	oldPath := asset.Path
	key := assetKey(*asset.CompanyUUID, asset.UUID)
	if err := s.Storage.Put(ctx, key, mimetype, in.Data); err != nil {
		return models.Asset{}, fmt.Errorf("store asset: %w", err)
	}

	filename := assetFilename(in.Filename, asset.UUID)
	size := int32(len(in.Data))
	asset.Collection = collectionOrDefault(in.Collection)
	asset.Filename = &filename
	asset.Path = &key
	asset.Mimetype = &mimetype
	asset.Size = &size
	if err := s.Repo.UpdateAssetFile(ctx, permissions, &asset); err != nil {
		s.removeFile(ctx, key)
		return models.Asset{}, err
	}

	if oldPath != nil && *oldPath != key {
		s.removeFile(ctx, *oldPath)
	}

	return s.Repo.GetAsset(permissions, id)
}

func (s *AssetService) DeleteAsset(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	asset, err := s.Repo.GetAsset(permissions, id)
	if err != nil {
		return err
	}

	if err := s.Repo.DeleteAsset(ctx, permissions, id); err != nil {
		return err
	}

	if asset.Path != nil {
		s.removeFile(ctx, *asset.Path)
	}

	return nil
}

func (s *AssetService) removeFile(ctx context.Context, key string) {
	if err := s.Storage.Delete(context.WithoutCancel(ctx), key); err != nil {
		s.Logger.Warn("failed to delete asset file", "key", key, "error", err)
	}
}

func detectAssetType(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyFile
	}
	if len(data) > MaxAssetSize {
		return "", ErrFileTooLarge
	}

	mimetype := http.DetectContentType(data)
	if !allowedAssetTypes[mimetype] {
		return "", ErrUnsupportedFileType
	}
	return mimetype, nil
}

func assetKey(companyId uuid.UUID, id uuid.UUID) string {
	return assetCollection + "/" + companyId.String() + "/" + id.String() + "/" + uuid.NewString()
}

func assetFilename(name string, id uuid.UUID) string {
	name = strings.TrimSpace(path.Base(strings.ReplaceAll(name, "\\", "/")))
	if name == "" || name == "." || name == "/" {
		return id.String()
	}
	if runes := []rune(name); len(runes) > 255 {
		name = string(runes[:255])
	}
	return name
}

func collectionOrDefault(collection *string) *string {
	if collection == nil || strings.TrimSpace(*collection) == "" {
		value := assetCollection
		return &value
	}
	value := strings.TrimSpace(*collection)
	return &value
}
