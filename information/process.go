package information

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func printIncorrectInfo() {
	fmt.Println("Correct: no")
	fmt.Println("Card Brand: -")
	fmt.Println("Card Issuer: -")
}

func getBrandName(number string, brandMap map[int]string) string {
	for key, val := range brandMap {
		keyStr := strconv.Itoa(key)
		if strings.HasPrefix(number, keyStr) {
			return val
		}
	}

	return ""
}

func getIssuerName(number string, issuerMap map[int]string) string {
	for key, val := range issuerMap {
		keyStr := strconv.Itoa(key)
		if strings.HasPrefix(number, keyStr) {
			return val
		}
	}
	return ""
}

func ProcessInformation(brandMap map[int]string, issuerMap map[int]string, numbers []string) bool {
	success := false
	for _, number := range numbers {
		if len(number) == 0 {
			return success
		}
		number = strings.Replace(number, " ", "", -1)
		fmt.Println(number)
		if !Validity(number) {
			printIncorrectInfo()
			return success
		}

		fmt.Println("Correct: yes")

		brandName := getBrandName(number, brandMap)
		if brandName == "" {
			fmt.Println("Card Brand: -")
		} else {
			fmt.Printf("Card Brand: %s\n", brandName)
		}

		issuerName := getIssuerName(number, issuerMap)
		if issuerName == "" {
			fmt.Println("Card Issuer: -")
		} else {
			fmt.Printf("Card Issuer: %s\n", issuerName)
			success = true
		}
	}

	return success
}

func ProcessStdinInformation(brandMap map[int]string, issuerMap map[int]string) bool {
	scannerStdin := bufio.NewScanner(os.Stdin)
	if err := scannerStdin.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading from stdin:", err)
		return false
	}
	correct := false
	for scannerStdin.Scan() {
		line := scannerStdin.Text()
		commands := strings.Fields(line)
		for _, number := range commands {
			number = strings.Replace(number, " ", "", -1)
			if len(number) == 0 {
				return false
			}
			fmt.Println(number)
			if !Validity(number) {
				printIncorrectInfo()
				return false
			}
			fmt.Println("Correct: yes")
			brandName := getBrandName(number, brandMap)
			if brandName == "" {
				fmt.Println("Card Brand: -")
			} else {
				fmt.Printf("Card Brand: %s\n", brandName)
			}

			issuerName := getIssuerName(number, issuerMap)
			if issuerName == "" {
				fmt.Println("Card Issuer: -")
			} else {
				fmt.Printf("Card Issuer: %s\n", issuerName)
				correct = true
			}

		}
	}

	return correct
}

func ProcessBrandIssuer(brand string, issuer string) (map[int]string, map[int]string, bool) {
	brandFile, err := os.Open(brand)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: could not open file: %s\n", brand)
		os.Exit(1)
	}
	issuerFile, err := os.Open(issuer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: could not open file: %s\n", issuer)
		os.Exit(1)
	}
	brandMap := make(map[int]string)
	issuerMap := make(map[int]string)
	scannerBrand := bufio.NewScanner(brandFile)
	scannerIssuer := bufio.NewScanner(issuerFile)
	for scannerBrand.Scan() {
		partsBrand := strings.Split(scannerBrand.Text(), ":")
		if len(partsBrand) != 2 {
			return brandMap, issuerMap, false
		}
		brand := partsBrand[0]
		prefix := partsBrand[1]
		prefixInt, err := strconv.Atoi(prefix)
		if err != nil {
			continue
		}

		brandMap[prefixInt] = brand
	}
	for scannerIssuer.Scan() {
		partsIssuer := strings.Split(scannerIssuer.Text(), ":")
		if len(partsIssuer) != 2 {
			return brandMap, issuerMap, false
		}
		issuer := partsIssuer[0]
		prefix := partsIssuer[1]
		prefixInt, err := strconv.Atoi(prefix)
		if err != nil {
			continue
		}

		issuerMap[prefixInt] = issuer
	}

	return brandMap, issuerMap, true
}

/*

   Visa uses 13- and 16-digit numbers.
   MasterCard uses 16-digit numbers.
   American Express uses 15-digit numbers.

*/
