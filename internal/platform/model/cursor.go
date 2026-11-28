package model

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/handler"
)

const (
	DefaultLimit = 50
	MaxLimit     = 200
	cursorPrefix = "p1:"
)

type CursorParams struct {
	Limit   int
	Cursor  string // raw ?cursor
	AfterID int64  // set by Normalise; 0 on the first page
}

// InvalidCursorError is one shared message: a cursor is server-generated, so a bad one is
// a client bug and there is nothing useful to tell the end user.
func InvalidCursorError() error {
	return handler.ErrorWithMessage(handler.CodeValidationFailed, "cursor is not a valid pagination cursor", nil)
}

// ParseLimit reads ?limit. Absent means the default page size; "0" or anything that is not
// a whole number in range is a 400, not a silent fallback to the default.
func ParseLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}

	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > MaxLimit {
		return 0, limitOutOfRangeError()
	}
	return limit, nil
}

func limitOutOfRangeError() error {
	return handler.ErrorWithMessage(handler.CodeValidationFailed,
		fmt.Sprintf("limit must be a whole number between 1 and %d", MaxLimit), nil)
}

// Normalise applies the default limit, bounds it, and decodes Cursor into AfterID.
func (p *CursorParams) Normalise() error {
	if p.Limit == 0 {
		p.Limit = DefaultLimit
	}
	if p.Limit < 1 || p.Limit > MaxLimit {
		return limitOutOfRangeError()
	}

	p.AfterID = 0
	if p.Cursor == "" {
		return nil
	}

	afterID, err := DecodeCursor(p.Cursor)
	if err != nil {
		return err
	}
	p.AfterID = afterID
	return nil
}

func EncodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(cursorPrefix + strconv.FormatInt(id, 10)))
}

func DecodeCursor(raw string) (int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return 0, InvalidCursorError()
	}

	body, ok := strings.CutPrefix(string(decoded), cursorPrefix)
	if !ok {
		return 0, InvalidCursorError()
	}

	id, err := strconv.ParseInt(body, 10, 64)
	if err != nil || id < 1 {
		return 0, InvalidCursorError()
	}
	return id, nil
}

// NewCursorResponse trims the lookahead row (the repository selects limit+1) and, when
// there was one, points NextCursor just after the last row kept.
func NewCursorResponse[T any](rows []T, limit int, idOf func(T) int64) *CursorResponse[T] {
	page := &CursorResponse[T]{Items: rows}

	if len(rows) > limit {
		page.Items = rows[:limit]
		next := EncodeCursor(idOf(page.Items[len(page.Items)-1]))
		page.NextCursor = &next
	}

	return page
}
