package handlers

import (
	"fmt"
	"time"
)

type CreateListingRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
	Status      string `json:"status"`
}

type CreateListingResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type ValidateError struct {
	Field   string
	Message string
}

func (e *ValidateError) Error() string {
	return fmt.Sprintf("validation error: field '%s' - %s", e.Field, e.Message)
}

func (req CreateListingRequest) Validate() error {
	if req.Title == "" {
		return &ValidateError{
			Field:   "title",
			Message: "title is required",
		}
	}
	if req.Description == "" {
		return &ValidateError{
			Field:   "description",
			Message: "description is required",
		}
	}
	if req.Price <= 0 {
		return &ValidateError{
			Field:   "price",
			Message: "price must be a positive number",
		}
	}
	if req.City == "" {
		return &ValidateError{
			Field:   "city",
			Message: "city is required",
		}
	}
	if req.Status == "" {
		return &ValidateError{
			Field:   "status",
			Message: "status is required",
		}
	}
	return nil
}
