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

func TestExtentDef(t *testing.T) {
	my := []string{"CUD", "WS"}
	ini := initialisms.ExtentDef(my...)

	t.Run("All", func(t *testing.T) {
		def := 0
		for range initialisms.Default.All() {
			def++
		}

		cnt := 0
		for range ini.All() {
			cnt++
		}
		if def+len(my) != cnt {
			t.Errorf("All() returns %d but expected %d", cnt, def+len(my))
			t.Fail()
		}

		cnt = 0
		for range ini.All() {
			cnt++
			break
		}
		if cnt != 1 {
			t.Error("All() should be breakable")
			t.Fail()
		}
	})

	t.Run("Find", func(t *testing.T) {
		cases := []struct {
			ident          string
			found          bool
			wrong, correct string
		}{
			// from ancestor
			{"AclRule", true, "Acl", "ACL"},
			// from own
			{"InvalidCud", true, "Cud", "CUD"},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				f, w, c := ini.Find(tt.ident)
				if tt.found != f || tt.wrong != w || tt.correct != c {
					t.Errorf("Find(%q) returns (%v, %q, %q), but expected (%v, %q, %q)", tt.ident, f, w, c, tt.found, tt.wrong, tt.correct)
					t.Fail()
				}
			})
		}
	})

	t.Run("Search", func(t *testing.T) {
		cases := []struct {
			ident string
			want  []string
		}{
			// from ancestor
			{"AclRule", []string{"Acl", "ACL"}},
			// from own
			{"InvalidCud", []string{"Cud", "CUD"}},
			// both
			{"ConvertXmlToCud", []string{"Xml", "XML", "Cud", "CUD"}},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				got := ini.Search(tt.ident)
				if slices.Compare(tt.want, got) != 0 {
					t.Errorf("Search(%q) returns %q, but expected %q", tt.ident, got, tt.want)
					t.Fail()
				}
			})
		}
	})

	t.Run("Fix", func(t *testing.T) {
		cases := []struct {
			ident string
			want  string
		}{
			// from ancestor
			{"AclRule", "ACLRule"},
			// from own
			{"InvalidCud", "InvalidCUD"},
			// both
			{"CudFromXml", "CUDFromXML"},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				got := ini.Fix(tt.ident)
				if tt.want != got {
					t.Errorf("Fix(%q) returns %q but expected %q", tt.ident, got, tt.want)
					t.Fail()
				}
			})
		}
	})

	t.Run("Prefixed", func(t *testing.T) {
		cases := []struct {
			ident string
			want  bool
			ini   string
		}{
			// from ancestor
			{"AclRule", true, "ACL"},
			// from own
			{"CudCount", true, "CUD"},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				got, ini := ini.Prefixed(tt.ident)
				if tt.want != got || tt.ini != ini {
					t.Errorf("Prefixed(%q) returns (%v, %q), but expected (%v, %q)", tt.ident, got, ini, tt.want, tt.ini)
					t.Fail()
				}
			})
		}
	})

	t.Run("PrefixToUpper", func(t *testing.T) {
		cases := []struct {
			ident string
			want  string
		}{
			// from ancestor
			{"AclRule", "ACLRule"},
			// from own
			{"CudCount", "CUDCount"},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				got := ini.PrefixToUpper(tt.ident)
				if tt.want != got {
					t.Errorf("PrefixToUpper(%q) returns %q, but expected %q", tt.ident, got, tt.want)
					t.Fail()
				}
			})
		}
	})

	t.Run("PrefixToLower", func(t *testing.T) {
		cases := []struct {
			ident string
			want  string
		}{
			// from ancestor
			{"AclRule", "aclRule"},
			// from own
			{"CudCount", "cudCount"},
		}

		for _, tt := range cases {
			t.Run(tt.ident, func(t *testing.T) {
				got := ini.PrefixToLower(tt.ident)
				if tt.want != got {
					t.Errorf("PrefixToLower(%q) returns %q, but expected %q", tt.ident, got, tt.want)
					t.Fail()
				}
			})
		}
	})
}
