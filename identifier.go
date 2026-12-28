/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms

// Finds a wrong initialism at the identifier.
//
// 	"MyJsonUnmarshaler" -> (true, "Json", "JSON")
func Find(ident string) (found bool, wrong string, correct string) {
	if len(ident) == 0 {
		return false, "", ""
	}
	for i, r := range regulars {
		if r.find.MatchString(ident) {
			return true, r.camel, initialisms[i]
		}
	}
	return false, "", ""
}

// Search all wrong initialisms at the identifier and returns a list of
// founded wrong-correct pairs.
//
// 	"SqlFromXml" -> ["Sql", "SQL", "Xml", "XML"]
func Search(ident string) []string {
	if len(ident) == 0 {
		return nil
	}
	var res []string
	for i, r := range regulars {
		if r.find.MatchString(ident) {
			res = append(res, r.camel, initialisms[i])
		}
	}
	return res
}

// Replace all wrong initialisms at the identifier and returns the result.
//
// 	"SqlFromXml" -> "SQLFromXML"
func Fix(ident string) string {
	s := ident
	for _, r := range regulars {
		s = r.find.ReplaceAllString(s, r.fixU)
	}
	return s
}

// Returns is the specified identifier starts from an initialism.
//
//	"aclRule" -> (true, "ACL")
//	"HttpRequest" -> (true, "HTTP")
//	"SQLQuery" -> (true, "SQL")
func Prefixed(ident string) (bool, string) {
	if len(ident) == 0 {
		return false, ""
	}
	for i, r := range regulars {
		if r.pref.MatchString(ident) {
			return true, initialisms[i]
		}
	}
	return false, ""
}

// If the specified identifier starts from an initialism on lower or camel case,
// then replaces it to upper case and returns the result.
//
//	"eofCheck" -> "EOFCheck"
//	"AclRule" -> "ACLRule"
func PrefixToUpper(ident string) string {
	if len(ident) == 0 {
		return ""
	}
	for _, r := range regulars {
		if r.pref.MatchString(ident) {
			return r.pref.ReplaceAllString(ident, r.fixU)
		}
	}
	return ident
}

// If the specified identifier starts from an initialism on upper or camel case,
// then replaces it to lower case and returns the result.
//
//	"ACLRule" -> "aclRule"
//	"DbConnect" -> "dbConnect"
func PrefixToLower(ident string) string {
	if len(ident) == 0 {
		return ""
	}
	for _, r := range regulars {
		if r.pref.MatchString(ident) {
			return r.pref.ReplaceAllString(ident, r.fixL)
		}
	}
	return ident
}
