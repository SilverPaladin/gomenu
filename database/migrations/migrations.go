package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2025_05_04_003344_create_screens_table", Run: createScreensTable},
	{Name: "2025_05_07_193502_create_collections_table", Run: createCollectionsTable},
	{Name: "2025_05_07_193503_create_columns_table", Run: createColumnsTable},
	{Name: "2025_05_08_012833_create_items_table", Run: createItemsTable},
	{Name: "2026_12_02_000000_add_sort_order_to_items_table", Run: addSortOrderToItemsTable},
}
