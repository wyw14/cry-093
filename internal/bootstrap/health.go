package bootstrap

import "context"

type Health struct {
	StoreReady       bool
	MigrationVersion int
}

func (h Health) Ready(_ context.Context) bool { return h.StoreReady && h.MigrationVersion >= 3 }
func (h Health) Details() map[string]any {
	return map[string]any{"store_ready": h.StoreReady, "migration_version": h.MigrationVersion, "status": h.Ready(context.Background())}
}
