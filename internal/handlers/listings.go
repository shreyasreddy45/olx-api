package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/shreyasreddy45/olx-api/internal/httpx"
	"github.com/shreyasreddy45/olx-api/internal/middleware"
)

type listing struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
	Status      string    `json:"status"`
}

type ListingHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewListingHandler(db *sql.DB, logger *slog.Logger) *ListingHandler {
	return &ListingHandler{
		db:     db,
		logger: logger,
	}
}

func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	rows, err := lh.db.QueryContext(ctx, "Select * from listings")
	if err != nil {
		lh.logger.Error("query listing error", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt, &l.Status); err != nil {
			lh.logger.Error("the scan error while getting from db", "error", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		lh.logger.Info("listing fecthced", "total", len(listings))
		listings = append(listings, l)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(listings)

}

func (lh ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.RequestIdKeyFromContext(ctx)
	id := r.PathValue("id")
	//lh.logger.Debug("debug log", "listing id", id)
	//lh.logger.Info("starting query", "listing id", id)
	//lh.logger.Warn("warn log", "listing warn", id)

	_, err := lh.db.ExecContext(ctx,
		"DELETE FROM listing where id = $1", id)
	if err != nil {
		lh.logger.Error("Error in deleting listing", "id", id, "RequestId", requestId, "error", err)
		//http.Error(w, "internal server error", http.StatusInternalServerError)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalEror)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListingHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.RequestIdKeyFromContext(ctx)
	var req CreateListingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lh.logger.Error("failed to decode", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "invalid body", httpx.CodeMalFormedJSON)
		return
	}

	reqErr := req.Validate()
	if reqErr != nil {
		var verr *ValidateError
		errors.As(reqErr, &verr)
		lh.logger.Error("validation error", "request_id", requestId, "error", reqErr)
		httpx.ValidateError(w, http.StatusUnprocessableEntity, reqErr.Error(), httpx.CodeValidationError, verr.Field)
		return
	}
	row := lh.db.QueryRowContext(ctx,
		"INSERT INTO listings (title,description,price,city,status) values ($1,$2,$3,$4,$5) RETURNING id,title,created_at",
		req.Title, req.Description, req.Price, req.City, req.Status)

	var out CreateListingResponse
	if err := row.Scan(&out.ID, &out.Title, &out.CreatedAt); err != nil {
		lh.logger.Error("failed to insert", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error", httpx.CodeInternalEror)
		return
	}
	lh.logger.Info("listing created", "request_id", requestId, "id", out.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
