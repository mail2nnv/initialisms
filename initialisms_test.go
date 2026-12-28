/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"testing"

	"github.com/voedger/voedger/pkg/goutils/strconvu/initialisms"
)

func TestAll(t *testing.T) {
	tests := []struct {
		name string // description of this test case
	}{
		{"common"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := initialisms.All()
			if len(got) == 0 {
				t.Error("All() should not be empty")
				t.Fail()
			}
		})
	}
}
