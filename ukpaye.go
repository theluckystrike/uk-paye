package ukpaye
// 2025/26 UK income tax (England/Wales/NI) + National Insurance. Estimates only.
func IncomeTax(gross float64) float64 {
	pa := 12570.0
	if gross > 100000 { pa -= (gross - 100000) / 2; if pa < 0 { pa = 0 } }
	taxable := gross - pa
	if taxable <= 0 { return 0 }
	tax := 0.0
	if taxable > 37700 { tax += 37700 * 0.20; taxable -= 37700 } else { return tax + taxable*0.20 }
	if taxable > 74870 { tax += 74870 * 0.40; taxable -= 74870 } else { return tax + taxable*0.40 }
	return tax + taxable*0.45
}
func NationalInsurance(earnings float64) float64 {
	if earnings <= 12570 { return 0 }
	main := earnings
	if main > 50270 { main = 50270 }
	ni := (main - 12570) * 0.08
	if earnings > 50270 { ni += (earnings - 50270) * 0.02 }
	return ni
}
