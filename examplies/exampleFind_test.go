/*
 * Copyright (c) 2026-present Sigma-Soft, Ltd.
 * @author: Nikolay Nikitin
 */

package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

func ExampleFind() {

	fmt.Println(initialisms.Find("AclRule"))
	fmt.Println(initialisms.Find("InvalidHttpRequest"))
	fmt.Println(initialisms.Find("Ideal_Sql_Xml"))

	// Output:
	//
	// true Acl ACL
	// true Http HTTP
	// true Sql SQL
}

func ExampleSearch() {

	fmt.Println(initialisms.Search("AclRule"))
	fmt.Println(initialisms.Search("InvalidHttpRequest"))
	fmt.Println(initialisms.Search("Ideal_Sql_Xml"))
	fmt.Println(initialisms.Search("Ident"))
	fmt.Println(initialisms.Search("CorrectID"))

	// Output:
	//
	// [Acl ACL]
	// [Http HTTP]
	// [Sql SQL Xml XML]
	// []
	// []
}
