package feature_test

import (
	"testing"

	"app/tests"
)

func TestLegacyImportPreservesProductionCountsAndSkipsOrphans(t *testing.T) {
	client := tests.New(t)

	client.Command(`menu:import-legacy C:\laragon\www\Menu\database\database.sqlite C:\laragon\www\Menu\storage\app\public --skip-images`).
		AssertSuccessful().
		AssertOutputContains("Imported 3 users, 4 screens, 13 columns, 24 collections, and 613 items.").
		AssertErrorOutputContains("Skipped 53 orphaned items.")

	client.AssertDatabaseCount("users", 3)
	client.AssertDatabaseCount("screens", 4)
	client.AssertDatabaseCount("columns", 13)
	client.AssertDatabaseCount("collections", 24)
	client.AssertDatabaseCount("items", 613)
}
