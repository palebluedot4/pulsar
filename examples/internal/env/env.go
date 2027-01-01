// Package env reads the environment variables that the examples' flags default
// to.
package env

import "os"

// Or returns the environment variable key, or def if it is unset.
func Or(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}
