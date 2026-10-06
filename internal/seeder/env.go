// backend/internal/seeder/env.go
package seeder

import "os"

func getEnvImpl(key string) string {
	return os.Getenv(key)
}
