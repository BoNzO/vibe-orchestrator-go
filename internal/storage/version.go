package storage

// SchemaVersion reports the latest embedded database migration version.
func SchemaVersion() int { return currentVersion }
