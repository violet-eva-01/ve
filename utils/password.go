// Package utils @author: Violet-Eva @date  : 2025/9/19 @notes :
package utils

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// NewPassword
// @Description:
// @param limits 0: digits, 1: lowers, 2:uppers, 3:chars
// @return str
// @return err
func NewPassword(digitsLen, lowersLen, uppersLen, charsLen int, newChars ...byte) (string, error) {

	var sb strings.Builder
	rand.NewSource(time.Now().UnixNano())
	digits := []byte("0123456789")
	lowers := []byte("abcdefghijklmnopqrstuvwxyz")
	uppers := []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	chars := []byte(",.<>!@#$%^&*()_=-[]{}|;:/?")
	if len(newChars) > 0 {
		chars = newChars
	}
	byteList := []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	passwordLength := 18 + rand.Intn(6)
	sb.WriteString(fmt.Sprintf("密码长度为: %d", passwordLength))
	leftPasswordLength := passwordLength - digitsLen - lowersLen - uppersLen - charsLen
	if leftPasswordLength < 0 {
		return "", fmt.Errorf("密码限制为:[%d]位数字,[%d]位小写字母,[%d]位大写字母.已超过密码的长度[%d],请重新指定密码限制", digitsLen, lowersLen, charsLen, passwordLength)
	}
	var result []byte
	sb.WriteString(fmt.Sprintf("至少取[%d]位数字", digitsLen))
	for i := 0; i < digitsLen; i++ {
		result = append(result, byteList[rand.Intn(len(digits))])
	}
	sb.WriteString(fmt.Sprintf("至少取[%d]位小写字母", lowersLen))
	for i := 0; i < lowersLen; i++ {
		result = append(result, byteList[rand.Intn(len(lowers))])
	}
	sb.WriteString(fmt.Sprintf("至少取[%d]位大写字母", uppersLen))
	for i := 0; i < uppersLen; i++ {
		result = append(result, byteList[rand.Intn(len(uppers))])
	}
	sb.WriteString(fmt.Sprintf("至少取[%d]位特殊字符", charsLen))
	for i := 0; i < charsLen; i++ {
		result = append(result, byteList[rand.Intn(len(chars))])
	}
	rand.NewSource(time.Now().UnixNano() + int64(rand.Intn(100)))
	for i := 0; i < leftPasswordLength; i++ {
		result = append(result, byteList[rand.Intn(len(byteList))])
	}
	rand.Shuffle(len(result), func(i, j int) {
		result[i], result[j] = result[j], result[i]
	})
	return string(result), nil
}
