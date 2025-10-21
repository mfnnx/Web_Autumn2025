package repository

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"context"
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) GetGases() ([]ds.Gas, error) {
	var gases []ds.Gas
	if err := r.db.
		Model(&ds.Gas{}).
		Order("id").
		Find(&gases).Error; err != nil {
		return nil, err
	}
	if len(gases) == 0 {
		return nil, fmt.Errorf("список газов пуст")
	}
	return gases, nil
}

func (r *Repository) GetGasByID(id uint32) (ds.Gas, error) {
	var s ds.Gas
	if err := r.db.
		Model(&ds.Gas{}).
		Where("id = ?", id).
		First(&s).Error; err != nil {
		return ds.Gas{}, err
	}
	return s, nil
}

func (r *Repository) SearchGases(title string) ([]ds.Gas, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return r.GetGases()
	}

	var gases []ds.Gas
	if err := r.db.
		Model(&ds.Gas{}).
		Where("title ILIKE ?", "%"+title+"%").
		Order("id").
		Find(&gases).Error; err != nil {
		return nil, err
	}
	return gases, nil
}

func (r *Repository) GetGasesFiltered(title string) ([]ds.Gas, int64, error) {
	var gases []ds.Gas
	var total int64

	query := r.db.Model(&ds.Gas{})
	if title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	gasesQuery := query.Order("id asc")
	if err := gasesQuery.Find(&gases).Error; err != nil {
		return nil, 0, err
	}

	return gases, total, nil
}

func (r *Repository) CreateGas(gas *ds.Gas) error {
	return r.db.Create(gas).Error
}

func (r *Repository) UpdateGas(id uint32, req ds.GasUpdateRequest) (ds.Gas, error) {
	var gas ds.Gas
	if err := r.db.First(&gas, id).Error; err != nil {
		return ds.Gas{}, err
	}

	if req.Title != nil {
		gas.Title = *req.Title
	}
	if req.Description != nil {
		gas.Description = *req.Description
	}
	if req.ImageURL != nil {
		gas.ImageURL = *req.ImageURL
	}

	if err := r.db.Save(&gas).Error; err != nil {
		return ds.Gas{}, err
	}

	return gas, nil
}

func (r *Repository) DeleteGas(id uint32) error {
	var gas ds.Gas
	var imageURLToDelete string

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&gas, id).Error; err != nil {
			return err
		}
		if gas.ImageURL != "" {
			imageURLToDelete = gas.ImageURL
		}
		if err := tx.Delete(&ds.Gas{}, id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return err
	}

	if imageURLToDelete != "" && r.minioClient != nil {
		parsedURL, err := url.Parse(imageURLToDelete)
		if err != nil {
			return nil
		}

		objectName := strings.TrimPrefix(parsedURL.Path, fmt.Sprintf("/%s/", r.bucketName))
		err = r.minioClient.RemoveObject(context.Background(), r.bucketName, objectName, minio.RemoveObjectOptions{})
		if err != nil {
			fmt.Printf("ERROR: failed to delete object '%s' from MinIO: %v\n", objectName, err)
		}
	}

	return nil
}

func (r *Repository) UploadGasImage(gasID uint32, fileHeader *multipart.FileHeader) (string, error) {
	if r.minioClient == nil {
		return "", fmt.Errorf("MinIO client not initialized")
	}

	var finalImageURL string
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var gas ds.Gas
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&gas, gasID).Error; err != nil {
			return fmt.Errorf("gas with id %d not found: %w", gasID, err)
		}

		if gas.ImageURL != "" {
			oldImageURL, err := url.Parse(gas.ImageURL)
			if err == nil {
				oldObjectName := strings.TrimPrefix(oldImageURL.Path, fmt.Sprintf("/%s/", r.bucketName))
				r.minioClient.RemoveObject(context.Background(), r.bucketName, oldObjectName, minio.RemoveObjectOptions{})
			}
		}

		fileName := fileHeader.Filename
		objectName := fileName

		file, err := fileHeader.Open()
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = r.minioClient.PutObject(context.Background(), r.bucketName, objectName, file, fileHeader.Size, minio.PutObjectOptions{
			ContentType: fileHeader.Header.Get("Content-Type"),
		})

		if err != nil {
			return fmt.Errorf("failed to upload to minio: %w", err)
		}

		imageURL := fmt.Sprintf("http://%s/%s/%s", r.minioEndpoint, r.bucketName, objectName)

		if err := tx.Model(&gas).Update("image_url", imageURL).Error; err != nil {
			return fmt.Errorf("failed to update gas image url in db: %w", err)
		}

		finalImageURL = imageURL
		return nil
	})
	if err != nil {
		return "", err
	}
	return finalImageURL, nil
}
