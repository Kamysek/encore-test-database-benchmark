package svc2

import (
	"fmt"
	"testing"

	"sdk.encore.dev/v2/encoretest"
)

func TestIsolatedPerTestDB(t *testing.T) {
	for i := range 15 {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			ctx := encoretest.Begin(t)

			var id int64
			err := DB.Write().QueryRow(
				ctx,
				"INSERT INTO items (user_id, name) VALUES ($1, $2) RETURNING id",
				fmt.Sprintf("user-%d", i),
				fmt.Sprintf("item-%d", i),
			).Scan(&id)
			if err != nil {
				t.Fatalf("insert item: %v", err)
			}

			if _, err := DB.Write().Exec(
				ctx,
				"INSERT INTO item_events (item_id, event_type) VALUES ($1, $2)",
				id,
				"created",
			); err != nil {
				t.Fatalf("insert event: %v", err)
			}

			var count int
			if err := DB.Read().QueryRow(ctx, "SELECT count(*) FROM items").Scan(&count); err != nil {
				t.Fatalf("count items: %v", err)
			}
			if count != 1 {
				t.Fatalf("expected 1 row, got %d", count)
			}
		})
	}
}
