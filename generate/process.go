package generate

func ProcessPickGenerate(number string, index int, starnum int) bool {
	success := true
	if starnum < len(number) && index < len(number) {
		success = GenerateRandom(number, index, starnum)
	} else {
		return false
	}
	return success
}

func ProcessGenerate(number string, index int, starnum int) bool {
	success := true
	if starnum < len(number) && index < len(number) {
		success = Generate(number, index, starnum)
	} else {
		return false
	}
	return success
}
