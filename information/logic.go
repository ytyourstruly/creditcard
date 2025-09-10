package information

import (
	. "creditcard/utils"
)

func Validity(s string) bool {
	return CheckLuhn(s)
}
