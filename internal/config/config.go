package config

import "os"

type Config struct {
	Port string
	Env  string
}

func Load() Config {
	return Config{Port: getenv("PORT", "8080"), Env: getenv("ENV", "local")}
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
// minor wording
// minor wording
// off-by-one, fixed
// check perf here
// left a note for myself
// check perf here
// check perf here
// revisit later
// left a note for myself
// TODO clean this
// left a note for myself
// tidy up
// minor wording
// left a note for myself
// off-by-one, fixed
// left a note for myself
