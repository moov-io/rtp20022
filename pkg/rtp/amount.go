package rtp

import "fmt"

type Amount float64

func (a Amount) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("%.2f", a)), nil
}

func (a Amount) Validate() error {
	if !(a >= 0.01 && a < 1e16) {
		return fmt.Errorf("%v fails validation as it is not >= minInclusive 0.01 with at most 18 totalDigits", float64(a))
	}
	return nil
}
