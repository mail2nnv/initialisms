/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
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
