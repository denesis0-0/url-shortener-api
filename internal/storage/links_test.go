package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLinkLifecycle(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://shortener:shortener@localhost:5433/shortener?sslmode=disable"
	}

	ctx := context.Background()

	db, err := NewPostgres(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	code := fmt.Sprintf("test%d", time.Now().UnixNano())
	originalURL := "https://example.com/test-link-lifecycle"

	createdLink, err := db.CreateLink(ctx, CreateLinkParams{
		Code:        code,
		OriginalURL: originalURL,
	})
	if err != nil {
		t.Fatalf("failed to create link: %v", err)
	}

	if createdLink.Code != code {
		t.Fatalf("expected code %s, got %s", code, createdLink.Code)
	}

	if createdLink.OriginalURL != originalURL {
		t.Fatalf("expected original url %s, got %s", originalURL, createdLink.OriginalURL)
	}

	activeLink, err := db.GetActiveLinkByCode(ctx, code)
	if err != nil {
		t.Fatalf("failed to get active link: %v", err)
	}

	if !activeLink.IsActive {
		t.Fatal("expected link to be active")
	}

	for i := 0; i < 3; i++ {
		if err := db.IncrementClickCount(ctx, code); err != nil {
			t.Fatalf("failed to increment click count: %v", err)
		}
	}

	linkWithStats, err := db.GetLinkByCode(ctx, code)
	if err != nil {
		t.Fatalf("failed to get link by code: %v", err)
	}

	if linkWithStats.ClickCount != 3 {
		t.Fatalf("expected click count 3, got %d", linkWithStats.ClickCount)
	}

	deactivatedLink, err := db.DeactivateLink(ctx, code)
	if err != nil {
		t.Fatalf("failed to deactivate link: %v", err)
	}

	if deactivatedLink.IsActive {
		t.Fatal("expected link to be inactive after deactivation")
	}

	_, err = db.GetActiveLinkByCode(ctx, code)
	if !errors.Is(err, ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound after deactivation, got %v", err)
	}
}
