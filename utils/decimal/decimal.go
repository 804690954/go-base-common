package decimal

import (
	"fmt"
	"github.com/shopspring/decimal"
)

//
// decimalString
//  @Description: 字符串小数自动补0
//  @param num
//  @return string
//
func DecimalString(num string) string {
	num1, _ := decimal.NewFromString(num)
	a, _ := num1.Float64()
	return fmt.Sprintf("%.2f", a)
}
