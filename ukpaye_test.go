package ukpaye

import "testing"

func TestIncomeTax(t *testing.T) {
	if IncomeTax(40000) <= 0 {
		t.Fail()
	}
}
func TestNI(t *testing.T) {
	if NationalInsurance(50000) <= 0 {
		t.Fail()
	}
}
