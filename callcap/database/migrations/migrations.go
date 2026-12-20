package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_19_000000_create_access_tables", Run: createAccessTables},
	{Name: "2026_12_19_000001_create_budget", Run: createBudget},
	{Name: "2026_12_20_000000_add_dispatch_state", Run: addDispatchState},
	{Name: "2026_12_20_000001_create_policy_changes", Run: createPolicyChanges},
}
