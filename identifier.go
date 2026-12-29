/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms

// Returns known initialisms.
func (ini Initialisms) All() func(func(string) bool) {
	return func(yield func(string) bool) {
		if anc := ini.anc; anc != nil {
			for s := range anc.All() {
				if !yield(s) {
					return
				}
			}
		}
		for _, s := range ini.s {
			if !yield(s) {
				return
			}
		}
	}
}

// Finds a wrong initialism at the identifier.
//
// 	"MyJsonUnmarshaler" -> (true, "Json", "JSON")
func (ini Initialisms) Find(ident string) (found bool, wrong, correct string) {
	if len(ident) == 0 {
		return false, "", ""
	}
	if anc := ini.anc; anc != nil {
		if f, w, c := anc.Find(ident); f {
			return f, w, c
		}
	}
	for i, r := range ini.r {
		if r.find.MatchString(ident) {
			return true, r.camel, ini.s[i]
		}
	}
	return false, "", ""
}

// Search all wrong initialisms at the identifier and returns a list of
// founded wrong-correct pairs.
//
// 	"SqlFromXml" -> ["Sql", "SQL", "Xml", "XML"]
func (ini Initialisms) Search(ident string) []string {
	if len(ident) == 0 {
		return nil
	}
	var res []string
	if anc := ini.anc; anc != nil {
		res = append(res, anc.Search(ident)...)
	}
	for i, r := range ini.r {
		if r.find.MatchString(ident) {
			res = append(res, r.camel, ini.s[i])
		}
	}
	return res
}

// Replace all wrong initialisms at the identifier and returns the result.
//
// 	"SqlFromXml" -> "SQLFromXML"
func (ini Initialisms) Fix(ident string) string {
	s := ident
	if anc := ini.anc; anc != nil {
		s = anc.Fix(s)
	}
	for _, r := range ini.r {
		s = r.find.ReplaceAllString(s, r.fixU)
	}
	return s
}

// Returns is the specified identifier starts from an initialism.
//
//	"aclRule" -> (true, "ACL")
//	"HttpRequest" -> (true, "HTTP")
//	"SQLQuery" -> (true, "SQL")
func (ini Initialisms) Prefixed(ident string) (bool, string) {
	if len(ident) == 0 {
		return false, ""
	}
	if anc := ini.anc; anc != nil {
		if p, s := anc.Prefixed(ident); p {
			return p, s
		}
	}
	for i, r := range ini.r {
		if r.pref.MatchString(ident) {
			return true, ini.s[i]
		}
	}
	return false, ""
}

// If the specified identifier starts from an initialism on lower or camel case,
// then replaces it to upper case and returns the result.
//
//	"eofCheck" -> "EOFCheck"
//	"AclRule" -> "ACLRule"
func (ini Initialisms) PrefixToUpper(ident string) string {
	if len(ident) == 0 {
		return ""
	}
	if anc := ini.anc; anc != nil {
		if s := anc.PrefixToUpper(ident); s != ident {
			return s
		}
	}
	for _, r := range ini.r {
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
func (ini Initialisms) PrefixToLower(ident string) string {
	if len(ident) == 0 {
		return ""
	}
	if anc := ini.anc; anc != nil {
		if s := anc.PrefixToLower(ident); s != ident {
			return s
		}
	}
	for _, r := range ini.r {
		if r.pref.MatchString(ident) {
			return r.pref.ReplaceAllString(ident, r.fixL)
		}
	}
	return ident
}
