/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

func ExampleFix() {

	fmt.Println(initialisms.Fix("AclRule"))
	fmt.Println(initialisms.Fix("InvalidHttpRequest"))
	fmt.Println(initialisms.Fix("MySql"))
	fmt.Println(initialisms.Fix("JsonId"))
	fmt.Println(initialisms.Fix("IdealApicalSiphon"))

	// Output:
	//
	// ACLRule
	// InvalidHTTPRequest
	// MySQL
	// JSONID
	// IdealApicalSiphon
}
