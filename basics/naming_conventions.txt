package basics

import "fmt"

type EmployeesGoogle struct {
	name    	string
	age			int
	isGay		bool
}

func main() {
	//PascalCase 
	// Ex: CalculateArea, UserInfo, NewHTTPRequest 
	// pascal case often used for structs, interfaces, enums

	//snake_case
	// user_id, first_name, http_request
	// snake_case used for files, folders...

	// UPPERCASE
	// UPPERCASE is constantly used for constants

	// mixedCase
	// Ex: javaScript, htmlDocument, isValid
	// we should used either mixedCase or snake_case for files, variables... Just 1 only
	const MAXRETRIES = 5

	var employeeID = 1001
	fmt.Print("employee", employeeID)
}
