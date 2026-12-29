
# `initialisms` package

The package `initialisms` provides initialism routines for Go.

## Installation

Install with the go get command:

```shell
go get github.com/mail2nnv/initialisms
```

## Find

```go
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
```

## Search

```go
package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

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
```

## Fix

```go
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
```

## Extent Default initialisms

```go
package initialisms_test

import (
	"fmt"

	"github.com/mail2nnv/initialisms"
)

func ExampleOwn() {

func ExampleExtentDef() {

	ini := initialisms.ExtentDef("SOAP")
	fmt.Println(ini.Fix("AclRule"))
	fmt.Println(ini.Fix("SoapServer"))

	// Output:
	//
	// ACLRule
	// SOAPServer
}
}
```
