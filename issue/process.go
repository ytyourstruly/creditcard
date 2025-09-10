package issue

import (
	"strconv"

	. "creditcard/generate"
)

func Issue(brandMap map[int]string, issuerMap map[int]string, brand string, issuer string) bool {
	firstPart := ""
	secondPart := ""
	for key := range brandMap {
		if brandMap[key] == brand {
			for key1 := range issuerMap {
				if issuerMap[key1] == issuer {
					if key1 > key {
						firstPart = strconv.Itoa(key1)
						secondPart = strconv.Itoa(key)
					} else {
						firstPart = strconv.Itoa(key)
						secondPart = strconv.Itoa(key1)
					}
				}
			}
		}
	}
	if len(firstPart) != 0 && len(secondPart) != 0 {
		if firstPart[0] != secondPart[0] {
			return false
		}
	}
	indexstar := 0
	starnum := 0
	if len(firstPart) == 0 {
		return false
	}
	starnum = 16 - len(firstPart)
	if starnum <= 0 {
		return false
	}

	indexstar = len(firstPart)

	return GenerateRandom(firstPart, indexstar, starnum)
}
