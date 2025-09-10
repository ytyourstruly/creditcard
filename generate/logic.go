package generate

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	. "creditcard/utils"
)

func Generate(s string, index int, starnum int) bool {
	newNumber := ""
	noerror := false
	for j := 0; j < int(math.Pow(10, float64(starnum))) && len(newNumber) <= len(s); j++ {
		newNumber = s[:index] + fmt.Sprintf(fmt.Sprintf("%%0%dd", starnum), j)
		if CheckLuhn(newNumber) {
			fmt.Println(newNumber)
			noerror = true
		}
	}
	if noerror {
		return true
	}

	return false
}

func GenerateRandom(s string, index int, starnum int) bool {
	newNumber := ""
	noerror := false
	counter := 0
	maxNum := 999999999999999999
	for !noerror {
		random := rand.Intn(int(math.Pow(10, float64(starnum))))
		newNumber = s[:index] + fmt.Sprintf(fmt.Sprintf("%%0%dd", starnum), random)
		newNumber = strings.Replace(newNumber, " ", "", -1)
		if CheckLuhn(newNumber) {
			fmt.Println(newNumber)
			noerror = true
		}
		counter++
		if counter > maxNum {
			return false
		}
	}
	if noerror {
		return true
	}
	return false
}
