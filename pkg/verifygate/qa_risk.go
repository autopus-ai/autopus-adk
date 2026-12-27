package verifygate

import (
	"strings"
	"unicode"
)

// QARisk escalates small changes on security, money and destructive paths.
// Match whole path words, including camel case, so author is not auth.
func QARisk(paths []string) bool {
	return qaPathMatch(paths, func(word string) bool {
		switch word {
		case "access", "acl", "auth", "authentication", "authorization", "authn", "authz", "billing", "checkout", "credential", "credentials", "crypto", "delete", "deletion", "drop", "encrypt", "iam", "login", "logout", "migration", "migrations", "oauth", "password", "payment", "payments", "permission", "permissions", "purge", "rbac", "refund", "remove", "revoke", "role", "roles", "secret", "secrets", "security", "session", "sessions", "token", "tokens", "truncate", "wipe":
			return true
		}
		return false
	})
}

// QASurface identifies entry points where a full round needs proof even
// when an agent did not volunteer a scenario.
func QASurface(paths []string) bool {
	return QARisk(paths) || qaPathMatch(paths, func(word string) bool {
		switch word {
		case "api", "cli", "cmd", "commands", "controller", "controllers", "endpoint", "endpoints", "handler", "handlers", "main", "page", "pages", "route", "routes", "router", "screen", "screens", "ui", "views", "tsx", "jsx", "vue", "svelte":
			return true
		}
		return false
	})
}

func qaPathMatch(paths []string, match func(string) bool) bool {
	for _, p := range paths {
		var b strings.Builder
		var prev rune
		for _, r := range p {
			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				b.WriteByte(' ')
			}
			b.WriteRune(unicode.ToLower(r))
			prev = r
		}
		for _, word := range strings.FieldsFunc(b.String(), func(r rune) bool { return !unicode.IsLetter(r) }) {
			if match(word) {
				return true
			}
		}
	}
	return false
}
