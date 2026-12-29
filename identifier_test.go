/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"slices"
	"testing"

	"github.com/mail2nnv/initialisms"
)

func TestAll(t *testing.T) {
	tests := []struct {
		name string // description of this test case
	}{
		{"common"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cnt := 0
			for range initialisms.All() {
				cnt++
				break
			}
			if cnt == 0 {
				t.Error("All() should not be empty")
				t.Fail()
			}
		})
	}
}

func TestFind(t *testing.T) {
	cases := []struct {
		s              string
		found          bool
		wrong, correct string
	}{
		{"", false, "", ""},
		// should find at start
		{"AclRule", true, "Acl", "ACL"},
		{"Ip1", true, "Ip", "IP"},
		{"Http_Req", true, "Http", "HTTP"},
		{"Xml", true, "Xml", "XML"},
		// should find at middle
		{"InvalidHttpRequest", true, "Http", "HTTP"},
		{"Ideal_Sql_Ts", true, "Sql", "SQL"},
		// should find at end
		{"MySql", true, "Sql", "SQL"},

		// should not found if ok
		{"ValidID", false, "", ""},
		// should not found if lower initialism at start
		{"idForUse", false, "", ""},
		// should not found if not a whole initialism
		{"Ident", false, "", ""},
		{"IdealApicalSiphon", false, "", ""},
	}

	for _, tt := range cases {
		t.Run(tt.s, func(t *testing.T) {
			f, w, c := initialisms.Find(tt.s)
			if tt.found != f || tt.wrong != w || tt.correct != c {
				t.Errorf("Find(%q) returns (%v, %q, %q), but expected (%v, %q, %q)", tt.s, f, w, c, tt.found, tt.wrong, tt.correct)
				t.Fail()
			}
		})
	}
}

func TestSearch(t *testing.T) {
	cases := []struct {
		s    string
		want []string
	}{
		{"", nil},
		// should find at start
		{"AclRule", []string{"Acl", "ACL"}},
		{"Ts1", []string{"Ts", "TS"}},
		{"Http_Req", []string{"Http", "HTTP"}},
		{"Xml", []string{"Xml", "XML"}},
		// should find at middle
		{"InvalidHttpRequest", []string{"Http", "HTTP"}},
		// should find at end
		{"MySql", []string{"Sql", "SQL"}},
		// should find if multiply
		{"XmlGuid", []string{"Guid", "GUID", "Xml", "XML"}},
		{"Ideal_Sql_Guid", []string{"Guid", "GUID", "Sql", "SQL"}},

		// should not found if ok
		{"ValidID", nil},
		// should not found if lower initialism at start
		{"idForUse", nil},
		// should not found if not a whole initialism
		{"Ident", nil},
		{"IdealApicalSiphon", nil},
	}

	for _, tt := range cases {
		t.Run(tt.s, func(t *testing.T) {
			got := initialisms.Search(tt.s)
			if slices.Compare(tt.want, got) != 0 {
				t.Errorf("Search(%q) returns %q, but expected %q", tt.s, got, tt.want)
				t.Fail()
			}
		})
	}
}

func TestFix(t *testing.T) {
	cases := []struct {
		s    string
		want string
	}{
		{"", ""},
		// should replace camel case to initialism at start
		{"AclRule", "ACLRule"},
		{"GUID1", "GUID1"},
		// should replace camel case to initialism at middle
		{"InvalidHttpRequest", "InvalidHTTPRequest"},
		// should replace camel case to initialism at end
		{"MySql", "MySQL"},
		// should multiply replaces
		{"TsId", "TSID"},

		// should no changes if ok
		{"ValidID", "ValidID"},
		// should no changes if lower initialism at start
		{"idForUse", "idForUse"},
		// should no changes if not a whole initialism
		{"Ident", "Ident"},
		{"IdealApicalSiphon", "IdealApicalSiphon"},

		// Partially
		{"Ideal_Ts_Id", "Ideal_TS_ID"},
	}

	for _, tt := range cases {
		t.Run(tt.s, func(t *testing.T) {
			got := initialisms.Fix(tt.s)
			if tt.want != got {
				t.Errorf("Fix(%q) returns %q but expected %q", tt.s, got, tt.want)
				t.Fail()
			}
		})
	}
}

func TestPrefixed(t *testing.T) {
	cases := []struct {
		ident string
		want  bool
		ini   string
	}{
		{"", false, ""},
		// should true if camel case prefix
		{"AclRule", true, "ACL"},
		// should true if lower case prefix
		{"httpPort", true, "HTTP"},

		// should false if prefix is not an initialism
		{"myDbTable", false, ""},
		// should false if if prefix is not a whole initialism
		{"idealCommand", false, ""},
	}

	for _, tt := range cases {
		t.Run(tt.ident, func(t *testing.T) {
			got, ini := initialisms.Prefixed(tt.ident)
			if tt.want != got || tt.ini != ini {
				t.Errorf("Prefixed(%q) returns (%v, %q), but expected (%v, %q)", tt.ident, got, ini, tt.want, tt.ini)
				t.Fail()
			}
		})
	}
}

func TestPrefixToUpper(t *testing.T) {
	cases := []struct {
		ident string
		want  string
	}{
		{"", ""},
		// should replace camel case to upper
		{"AclRule", "ACLRule"},
		// should replace lower case to upper
		{"httpPort", "HTTPPort"},

		// should no changes if upper to upper
		{"DBNode", "DBNode"},
		// should no changes if prefix is not an initialism
		{"myDbTable", "myDbTable"},
		// should no changes if prefix is not a whole initialism
		{"idealCommand", "idealCommand"},
	}

	for _, tt := range cases {
		t.Run(tt.ident, func(t *testing.T) {
			got := initialisms.PrefixToUpper(tt.ident)
			if tt.want != got {
				t.Errorf("PrefixToUpper(%q) returns %q, but expected %q", tt.ident, got, tt.want)
				t.Fail()
			}
		})
	}
}

func TestPrefixToLower(t *testing.T) {
	cases := []struct {
		ident string
		want  string
	}{
		{"", ""},
		// should replace camel case to lower
		{"AclRule", "aclRule"},
		// should replace upper case to lower
		{"HTTPPort", "httpPort"},

		// should no changes if lower to lower
		{"dbNode", "dbNode"},
		// should no changes if prefix is not an initialism
		{"MyDbTable", "MyDbTable"},
		// should no changes if prefix is not a whole initialism
		{"IdealCommand", "IdealCommand"},
	}

	for _, tt := range cases {
		t.Run(tt.ident, func(t *testing.T) {
			got := initialisms.PrefixToLower(tt.ident)
			if tt.want != got {
				t.Errorf("PrefixToLower(%q) returns %q, but expected %q", tt.ident, got, tt.want)
				t.Fail()
			}
		})
	}
}
