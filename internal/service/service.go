package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"short_url/internal/models"
	"short_url/internal/repository"
	"time"

	"github.com/google/uuid"
)

type URLService interface {
	CreateShortURL(ctx context.Context, inputURL string) (models.URL, error)
	GiveInputURLByCode(ctx context.Context, shortCode string) (string, error)
	GiveURLByID(ctx context.Context, id uuid.UUID) (models.URL, error)
	GiveAllShortURL(ctx context.Context) ([]models.URL, error)
	DeleteShortURL(ctx context.Context, id uuid.UUID) error
}

type urlService struct {
	r repository.URLRepository
}

func NewURLService(repo repository.URLRepository) *urlService {
	return &urlService{r: repo}
}

func (r *urlService) CreateShortURL(ctx context.Context, inputURL string) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	code, err := generateShortCode()
	if err != nil {
		return models.URL{}, err
	}

	url := models.URL{
		ID:        uuid.New(),
		InputURL:  inputURL,
		ShortCode: code,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: nil,
	}

	err = r.r.CreateShortURL(ctx, url)
	if err != nil {
		return models.URL{}, err
	}

	return url, nil
}

func (r *urlService) GiveInputURLByCode(ctx context.Context, shortCode string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	inputURL, err := r.r.GiveInputUrlShort(ctx, shortCode)
	if err != nil {
		return "", err
	}

	return inputURL, nil
}

func (r *urlService) GiveURLByID(ctx context.Context, id uuid.UUID) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	url, err := r.r.GiveUrlID(ctx, id)
	if err != nil {
		return models.URL{}, err
	}

	return url, nil
}

func (r *urlService) GiveAllShortURL(ctx context.Context) ([]models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	urls, err := r.r.GeveAllURL(ctx)
	if err != nil {
		return []models.URL{}, err
	}

	return urls, nil
}

func (r *urlService) DeleteShortURL(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	err := r.r.SoftDeleteUrlByID(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func generateShortCode() (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b)[:5], nil
}
