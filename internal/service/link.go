package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"shortly/internal/entity"
	"shortly/internal/repository"
	"shortly/internal/service/shortener"
)

type LinkService interface {
	Create(ctx context.Context, originalURL string) (entity.Link, error)
	GetByCode(ctx context.Context, code string) (entity.Link, error)
	Delete(ctx context.Context, code string) error
}

type linkService struct {
	repo repository.LinkRepository
}

func NewLinkService(repo repository.LinkRepository) LinkService {
	return &linkService{repo: repo}
}

func (s *linkService) Create(ctx context.Context, originalURL string) (entity.Link, error) {
	// Проверяем бизнес-правило. Это "ожидаемая" ошибка.
	if _, err := url.ParseRequestURI(originalURL); err != nil {
		return entity.Link{}, ErrInvalidURL
	}

	const maxAttempts = 5
	var newLink entity.Link

	for i := 0; i < maxAttempts; i++ {
		link := entity.Link{
			OriginalURL: originalURL,
			ShortCode:   shortener.GenerateShortCode(),
		}

		_, err := s.repo.Save(ctx, link)
		if err != nil {
			// Обрабатываем "ожидаемую" ошибку от репозитория - это часть бизнес-логики.
			if errors.Is(err, repository.ErrCodeAlreadyExists) {
				continue // Пробуем снова
			}
			// Любая другая ошибка - "неожиданная". Заворачиваем и передаем наверх для логирования.
			return entity.Link{}, fmt.Errorf("service: Create: %w", err)
		}

		newLink = link
		break
	}

	// Если не удалось создать ссылку - это "неожиданная" ошибка.
	// Хендлер не сможет ее обработать иначе, чем вернуть 500.
	if newLink.ShortCode == "" {
		return entity.Link{}, fmt.Errorf("service: Create: failed to generate unique code after %d attempts", maxAttempts)
	}

	return newLink, nil
}

func (s *linkService) GetByCode(ctx context.Context, code string) (entity.Link, error) {
	link, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		// Преобразуем "ожидаемую" ошибку репозитория в "ожидаемую" ошибку сервиса.
		if errors.Is(err, repository.ErrLinkNotFound) {
			return entity.Link{}, ErrLinkNotFound
		}
		// "Неожиданную" ошибку заворачиваем и передаем наверх.
		return entity.Link{}, fmt.Errorf("service: GetByCode: %w", err)
	}
	return link, nil
}

func (s *linkService) Delete(ctx context.Context, code string) error {
	err := s.repo.Delete(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrLinkNotFound) {
			return ErrLinkNotFound
		}
		return fmt.Errorf("service: Delete: %w", err)
	}
	return nil
}
