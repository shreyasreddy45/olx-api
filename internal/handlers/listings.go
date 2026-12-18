package handlers

import (
	"database/sql"
	"encoding/json"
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
