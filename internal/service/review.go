package service

import (
	"errors"
	"pizzaria/internal/models"
)

func ValidateRatingReview(rating models.Review) error {
	if rating.Rating < 1 || rating.Rating > 5 {
		return errors.New("Rating deve estar entre 0 e 5")
	}
	return nil
}
