package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/config"
)

type Handler struct {
	Config *config.Config
}

func New(config *config.Config) *Handler {
	return &Handler{
		Config: config,
	}
}

func (h *Handler) ReturnWithJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if statusCode == http.StatusNoContent {
		return
	}

	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("handler: encode response failed", "type", fmt.Sprintf("%T", v), "err", err)
	}
}

// maxBodyBytes caps a request body. These endpoints carry a handful of short
// strings, so anything larger is a mistake or an attempt to make us allocate.
const maxBodyBytes = 1 << 20

// DecodeJSON reads exactly one JSON object and rejects unknown fields, so a
// mistyped field name fails loudly instead of being ignored.
func (h *Handler) DecodeJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	if err := decoder.Decode(new(struct{})); !errors.Is(err, io.EOF) {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

func (h *Handler) ExtractUserIDFromContext(ctx context.Context) *int64 {
	if userID, ok := ctx.Value(config.ContextKeyUserID).(int64); ok && userID > 0 {
		return &userID
	}
	return nil
}

func (h *Handler) ExtractAppIDFromContext(ctx context.Context) *string {
	if appID, ok := ctx.Value(config.ContextKeyAppID).(string); ok && appID != "" {
		return &appID
	}
	return nil
}
