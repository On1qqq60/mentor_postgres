package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"short_url/internal/models"
	"short_url/internal/repository"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrAliasTaken     = errors.New("alias already exists")
	ErrNotFound       = errors.New("not found")
)

type URLService interface {
	CreateShortURL(ctx context.Context, inputURL, alias string) (models.URL, error)
	GiveInputURLByCode(ctx context.Context, shortCode string) (string, error)
	GiveURLByID(ctx context.Context, id uuid.UUID) (models.URL, error)
	GiveAllShortURL(ctx context.Context) ([]models.URL, error)
	UpdateShortURL(ctx context.Context, id uuid.UUID, inputURL, alias string) (models.URL, error)
	DeleteShortURL(ctx context.Context, id uuid.UUID) error
}

type urlService struct {
	r repository.URLRepository
}

func NewURLService(repo repository.URLRepository) *urlService {
	return &urlService{r: repo}
}

func (r *urlService) CreateShortURL(ctx context.Context, inputURL, alias string) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	if err := validateInputURL(inputURL); err != nil {
		return models.URL{}, err
	}

	code, err := r.resolveAlias(ctx, alias, uuid.Nil)
	if err != nil {
		return models.URL{}, err
	}

	now := time.Now()
	item := models.URL{
		ID:        uuid.New(),
		InputURL:  inputURL,
		ShortCode: code,
		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: nil,
	}

	err = r.r.CreateShortURL(ctx, item)
	if err != nil {
		return models.URL{}, mapRepoError(err)
	}

	return item, nil
}

func (r *urlService) GiveInputURLByCode(ctx context.Context, shortCode string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	inputURL, err := r.r.GiveInputUrlShort(ctx, shortCode)
	if err != nil {
		return "", mapRepoError(err)
	}

	return inputURL, nil
}

func (r *urlService) GiveURLByID(ctx context.Context, id uuid.UUID) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	item, err := r.r.GiveUrlID(ctx, id)
	if err != nil {
		return models.URL{}, mapRepoError(err)
	}

	return item, nil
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

func (r *urlService) UpdateShortURL(ctx context.Context, id uuid.UUID, inputURL, alias string) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	current, err := r.r.GiveUrlID(ctx, id)
	if err != nil {
		return models.URL{}, mapRepoError(err)
	}

	if inputURL != "" {
		if err := validateInputURL(inputURL); err != nil {
			return models.URL{}, err
		}
		current.InputURL = inputURL
	}

	if alias != "" {
		code, err := r.resolveAlias(ctx, alias, current.ID)
		if err != nil {
			return models.URL{}, err
		}
		current.ShortCode = code
	}

	current.UpdatedAt = time.Now()
	if err := r.r.UpdateURL(ctx, current); err != nil {
		return models.URL{}, mapRepoError(err)
	}

	return current, nil
}

func (r *urlService) DeleteShortURL(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	err := r.r.SoftDeleteUrlByID(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	return nil
}

func (r *urlService) resolveAlias(ctx context.Context, alias string, currentID uuid.UUID) (string, error) {
	alias = strings.TrimSpace(alias)
	if alias != "" {
		exists, err := r.r.AliasExists(ctx, alias)
		if err != nil {
			return "", err
		}
		if exists {
			if currentID != uuid.Nil {
				current, err := r.r.GiveUrlID(ctx, currentID)
				if err == nil && current.ShortCode == alias {
					return alias, nil
				}
			}
			return "", ErrAliasTaken
		}
		return alias, nil
	}

	for i := 0; i < 5; i++ {
		code, err := generateShortCode()
		if err != nil {
			return "", err
		}
		exists, err := r.r.AliasExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}

	return "", ErrAliasTaken
}

func validateInputURL(inputURL string) error {
	inputURL = strings.TrimSpace(inputURL)
	if inputURL == "" {
		return ErrInvalidRequest
	}

	parsed, err := url.ParseRequestURI(inputURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ErrInvalidRequest
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidRequest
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

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrAliasTaken):
		return ErrAliasTaken
	default:
		return err
	}
}
