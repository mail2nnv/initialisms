/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

func ExampleExtentDef() {

	ini := initialisms.ExtentDef("SOAP")
	fmt.Println(ini.Fix("AclRule"))
	fmt.Println(ini.Fix("SoapServer"))

	// Output:
	//
	// ACLRule
	// SOAPServer
}
