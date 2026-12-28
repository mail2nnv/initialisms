/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

func ExamplePrefixed() {

	// should true if camel case prefix
	fmt.Println(initialisms.Prefixed("AclRule"))
	// should true if lower case prefix
	fmt.Println(initialisms.Prefixed("httpPort"))

	// Output:
	//
	// true ACL
	// true HTTP
}

func ExamplePrefixToUpper() {

	// should replace camel case to upper
	fmt.Println(initialisms.PrefixToUpper("AclRule"))
	// should replace lower case to upper
	fmt.Println(initialisms.PrefixToUpper("httpPort"))

	// should no changes if upper to upper
	fmt.Println(initialisms.PrefixToUpper("DBNode"))
	// should no changes if prefix is not a whole initialism
	fmt.Println(initialisms.PrefixToUpper("idealCommand"))

	// Output:
	//
	// ACLRule
	// HTTPPort
	// DBNode
	// idealCommand
}

func ExamplePrefixToLower() {

	// should replace camel case to lower
	fmt.Println(initialisms.PrefixToLower("AclRule"))
	// should replace upper case to lower
	fmt.Println(initialisms.PrefixToLower("HTTPPort"))

	// should no changes if lower to lower
	fmt.Println(initialisms.PrefixToLower("dbNode"))
	// should no changes if prefix is not a whole initialism
	fmt.Println(initialisms.PrefixToLower("IdealCommand"))

	// Output:
	//
	// aclRule
	// httpPort
	// dbNode
	// IdealCommand
}
