package validate

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ProcessArgsValidate(numbers []string) bool {
	success := false
	for _, num := range numbers {
		if len(num) == 0 {
			return false
		}
		num = strings.Replace(num, " ", "", -1)
		result := Validate(num)
		if result == "OK" {
			fmt.Println(result)
			success = true
		} else {
			fmt.Fprintln(os.Stderr, result)
			return false
		}
	}
	return success
}

func ProcessStdinValidate() bool {
	scanner := bufio.NewScanner(os.Stdin)
	success := false
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading from stdin:", err)
		return false
	}
	for scanner.Scan() {
		line := scanner.Text()
		numbers := strings.Fields(line)
		if len(numbers) == 0 {
			return false
		}
		for _, num := range numbers {
			num = strings.Replace(num, " ", "", -1)
			result := Validate(num)
			if result == "OK" {
				fmt.Println(result)
				success = true
			} else {
				fmt.Fprintln(os.Stderr, result)
				return false
			}
		}
	}

	return success
}
