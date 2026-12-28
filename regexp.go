/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms

import (
	"fmt"
	"regexp"
	"strings"
)

type re struct {
	camel string        // Acl
	find  regexp.Regexp // (Acl)([A-Z]|[0-9]|_|$)
	pref  regexp.Regexp // ^(ACL|acl|Acl)([A-Z]|[0-9]|_|$)
	fixU  string        // ACL$2
	fixL  string        // acl$2
}

var regulars = func() []re {
	r := make([]re, len(initialisms))
	for i := range initialisms {
		ini := initialisms[i]
		lower := strings.ToLower(ini)
		r[i].camel = ini[:1] + lower[1:]

		r[i].find = *regexp.MustCompile(fmt.Sprintf(`(%s)([A-Z]|[0-9]|_|$)`,
			r[i].camel))
		r[i].pref = *regexp.MustCompile(fmt.Sprintf(`^(%s|%s|%s)([A-Z]|[0-9]|_|$)`,
			ini, lower, r[i].camel))
		r[i].fixU = fmt.Sprintf(`%s$2`, ini)
		r[i].fixL = fmt.Sprintf(`%s$2`, lower)
	}

	return r
}()
