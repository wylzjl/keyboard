// Package keyboard reads user input from the keyboard
package keyboard

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// GetFloat read a floating-point number from the keyboard
// It returns the number read and any error encountered.
func GetFloat() (float64, error) {
	reader := bufio.NewReader(os.Stdin)
	// 使用 空白标识符(_) 忽略错误处理
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	fmt.Println("You entered:", input)
	floatNum, err := strconv.ParseFloat(strings.TrimSpace(input), 64) // 将输入的字符串转换为数字
	if err != nil {
		return 0, err
	}
	return floatNum, nil
}
