package main

import (
	"fmt"
	"os"
	"strings"

	"creditcard/generate"
	"creditcard/information"
	"creditcard/issue"
	"creditcard/validate"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "No flags")
		os.Exit(1)
	}

	command := args[1]
	var ok bool

	switch command {
	case "validate":
		ok = handleValidate(args)
	case "generate":
		ok = handleGenerate(args)
	case "information":
		ok = handleInformation(args)
	case "issue":
		ok = handleIssue(args)
	default:
		fmt.Fprintln(os.Stderr, "Unknown command")
		os.Exit(1)
	}

	if ok {
		os.Exit(0)
	} else {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
}

func handleValidate(args []string) bool {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "No credit card number")
		return false
	}
	if args[2] == "--stdin" {
		return validate.ProcessStdinValidate()
	}

	return validate.ProcessArgsValidate(args[2:])
}

func handleGenerate(args []string) bool {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "No credit card number")
		return false
	}

	var number string
	if args[2] == "--pick" {
		if len(args) < 4 {
			fmt.Fprintln(os.Stderr, "No credit card number")
			return false
		}
		number = args[3]
	} else {
		number = args[2]
	}
	number = strings.Replace(number, " ", "", -1)
	if !isValidPattern(number) {
		return false
	}

	counter, index := countAsterisks(number)
	if counter == 0 || counter > 4 {
		fmt.Fprintln(os.Stderr, "Invalid number!")
		os.Exit(1)
		return false
	}

	length := len(number)
	if !(length == 13 || length == 15 || length == 16 || length == 14) {
		fmt.Fprintln(os.Stderr, "Invalid number:", number)
		os.Exit(1)
		return false
	}

	if args[2] == "--pick" {
		return generate.ProcessPickGenerate(number, index, counter)
	}

	return generate.ProcessGenerate(number, index, counter)
}

func handleInformation(args []string) bool {
	if len(args) < 5 {
		fmt.Fprintln(os.Stderr, "Invalid information")
		return false
	}

	brand := getFlagValue(args[2], "--brands=")
	issuer := getFlagValue(args[3], "--issuers=")
	if brand == "" || issuer == "" {
		fmt.Fprintln(os.Stderr, "Invalid information")
		return false
	}

	brandMap, issuerMap, success := information.ProcessBrandIssuer(brand, issuer)
	if !success {
		return false
	}

	if args[4] == "--stdin" {
		return information.ProcessStdinInformation(brandMap, issuerMap)
	}

	return information.ProcessInformation(brandMap, issuerMap, args[4:])
}

func handleIssue(args []string) bool {
	if len(args) < 6 {
		fmt.Fprintln(os.Stderr, "Insufficient arguments for issue.")
		return false
	}

	brand := getFlagValue(args[2], "--brands=")
	issuer := getFlagValue(args[3], "--issuers=")
	brandName := getFlagValue(args[4], "--brand=")
	issueName := getFlagValue(args[5], "--issuer=")

	if brand == "" || issuer == "" || brandName == "" || issueName == "" {
		fmt.Fprintln(os.Stderr, "Missing required flags for issuing.")
		return false
	}

	brandMap, issuerMap, success := information.ProcessBrandIssuer(brand, issuer)
	if !success {
		return false
	}
	return issue.Issue(brandMap, issuerMap, brandName, issueName)
}

func getFlagValue(arg, prefix string) string {
	if strings.HasPrefix(arg, prefix) {
		return strings.TrimPrefix(arg, prefix)
	}
	return ""
}

func isValidPattern(number string) bool {
	met := false
	for _, ch := range number {
		if ch != '*' && (ch < '0' || ch > '9') {
			fmt.Fprintf(os.Stderr, "%s", number)
			return false
		}
		if ch == '*' {
			met = true
		}
		if ch >= '0' && ch <= '9' && met {
			return false
		}
	}
	return true
}

func countAsterisks(number string) (count int, firstIndex int) {
	for i, ch := range number {
		if ch == '*' {
			if count == 0 {
				firstIndex = i
			}
			count++
		}
	}
	return
}
