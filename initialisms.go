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

// Finds a wrong initialism at the identifier.
//
// 	"MyJsonUnmarshaler" -> (true, "Json", "JSON")
func Find(ident string) (found bool, wrong, correct string) {
	return def.Find(ident)
}

// Search all wrong initialisms at the identifier and returns a list of
// founded wrong-correct pairs.
//
// 	"SqlFromXml" -> ["Sql", "SQL", "Xml", "XML"]
func Search(ident string) []string {
	return def.Search(ident)
}

// Replace all wrong initialisms at the identifier and returns the result.
//
// 	"SqlFromXml" -> "SQLFromXML"
func Fix(ident string) string {
	return def.Fix(ident)
}

// Returns is the specified identifier starts from an initialism.
//
//	"aclRule" -> (true, "ACL")
//	"HttpRequest" -> (true, "HTTP")
//	"SQLQuery" -> (true, "SQL")
func Prefixed(ident string) (bool, string) {
	return def.Prefixed(ident)
}

// If the specified identifier starts from an initialism on lower or camel case,
// then replaces it to upper case and returns the result.
//
//	"eofCheck" -> "EOFCheck"
//	"AclRule" -> "ACLRule"
func PrefixToUpper(ident string) string {
	return def.PrefixToUpper(ident)
}

// If the specified identifier starts from an initialism on upper or camel case,
// then replaces it to lower case and returns the result.
//
//	"ACLRule" -> "aclRule"
//	"DbConnect" -> "dbConnect"
func PrefixToLower(ident string) string {
	return def.PrefixToLower(ident)
}

type Initialisms interface {
	// Iterate all initialisms.
	All() func(func(string) bool)

	// Finds a wrong initialism at the identifier.
	//
	// 	"MyJsonUnmarshaler" -> (true, "Json", "JSON")
	Find(string) (found bool, wrong, correct string)

	// Search all wrong initialisms at the identifier and returns a list of
	// founded wrong-correct pairs.
	//
	// 	"SqlFromXml" -> ["Sql", "SQL", "Xml", "XML"]
	Search(string) []string

	// Replace all wrong initialisms at the identifier and returns the result.
	//
	// 	"SqlFromXml" -> "SQLFromXML"
	Fix(string) string

	// Returns is the specified identifier starts from an initialism.
	//
	//	"aclRule" -> (true, "ACL")
	//	"HttpRequest" -> (true, "HTTP")
	//	"SQLQuery" -> (true, "SQL")
	Prefixed(string) (bool, string)

	// If the specified identifier starts from an initialism on lower or camel case,
	// then replaces it to upper case and returns the result.
	//
	//	"eofCheck" -> "EOFCheck"
	//	"AclRule" -> "ACLRule"
	PrefixToUpper(string) string

	// If the specified identifier starts from an initialism on upper or camel case,
	// then replaces it to lower case and returns the result.
	//
	//	"ACLRule" -> "aclRule"
	//	"DbConnect" -> "dbConnect"
	PrefixToLower(string) string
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
	// my special
	"WS",
}

type ini struct {
	anc *ini
	s   []string
	r   []re
}

var def = ini{
	s: initialisms,
	r: regulars(initialisms),
}
