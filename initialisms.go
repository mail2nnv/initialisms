/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms

// Returns known initialisms.
func All() func(func(string) bool) {
	return func(yield func(string) bool) {
		for _, s := range initialisms {
			if !yield(s) {
				break
			}
		}
	}
}

// Copied from resource:
//
// https://github.com/dominikh/go-tools/blob/master/config/config.go
var initialisms = []string{
	"ACL", "API", "ASCII", "CPU", "CSS", "DNS",
	"EOF", "GUID", "HTML", "HTTP", "HTTPS", "ID",
	"IP", "JSON", "QPS", "RAM", "RPC", "SLA",
	"SMTP", "SQL", "SSH", "TCP", "TLS", "TTL",
	"UDP", "UI", "GID", "UID", "UUID", "URI",
	"URL", "UTF8", "VM", "XML", "XMPP", "XSRF",
	"XSS", "SIP", "RTP", "AMQP", "DB", "TS",
	// voedger special
	"WS",
}
