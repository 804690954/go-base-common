package vin

import (
	"regexp"
	"strconv"
)

//VIN码各位数字的“对应值”
var valueMap = map[byte]int{
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7, '8': 8,
	'9': 9, 'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8,
	'J': 1, 'K': 2, 'L': 3, 'M': 4, 'N': 5, 'P': 7, 'R': 9, 'S': 2, 'T': 3,
	'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9,
}

//加权值. 因为第9位权重为0，所以原来是什么字符不影响结果，可以方便后面计算
var weight = [...]int{
	8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2,
}

func VerifyVin(vin string) bool {
	// 正则VIN中不会包含 I、O、Q 三个英文字母.
	if len(vin) == 0 || !regexp.MustCompile(`^[0-9A-HJ-NPR-Z]{17}$`).MatchString(vin) {
		return false
	}
	sum := 0
	isRepeat := true
	for i := 0; i < len(vin); i++ {
		// VIN码从从第一位开始，码数字的对应值×该位的加权值，计算全部17位的乘积值相加
		sum += valueMap[vin[i]] * weight[i]
		if isRepeat && i > 0 {
			if i != 9 {
				isRepeat = vin[i] == vin[i-1]
			} else {
				isRepeat = vin[i] == vin[i-2]
			}
		}
	}
	//VIN码从从第一位开始，码数字的对应值×该位的加权值，计算全部17位的乘积值相加除以11，所得的余数，即为第九位校验值.
	remainder := sum % 11
	nine := vin[8]
	if isRepeat {
		return false
	}
	nineVal, _ := strconv.Atoi(string(nine))
	//加权值与第几位数验证||若余数为10，即为字母Ｘ
	return remainder == nineVal || (remainder == 10 && nine == 'X')
}
