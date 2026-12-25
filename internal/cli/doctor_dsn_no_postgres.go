//go:build no_postgres

package cli

import (
	"regexp"
	"strings"
)

var (
	dsnKeywordForm      = regexp.MustCompile(`^\s*[A-Za-z_]+\s*=`)
	dsnPasswordParam    = regexp.MustCompile(`(?i)\b((?:ssl)?password\s*=\s*)('(?:[^'\\]|\\.)*'|[^\s&]+)`)
	dsnUserinfoPassword = regexp.MustCompile(`(://[^\s:/?#@]*):\S*@`)
)

func redactDSN(dsn string) string {
	if !looksLikePostgresDSN(dsn) {
		return dsn
	}
	return maskDSNPasswords(dsn)
}

func looksLikePostgresDSN(dsn string) bool {
	lower := strings.ToLower(strings.TrimSpace(dsn))
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") || strings.Contains(dsn, "://") {
		return true
	}
	return dsnKeywordForm.MatchString(dsn)
}

func maskDSNPasswords(dsn string) string {
	out := dsnPasswordParam.ReplaceAllString(dsn, "${1}***")
	return dsnUserinfoPassword.ReplaceAllString(out, "${1}:***@")
}
