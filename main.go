package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	fmt.Println("*** 健康診断ウィザード ***")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("名前を入力してください:\n")
	// Enterまでの一行を読み取る
	if !scanner.Scan() {
		err := scanner.Err()
		if err != nil {
			log.Fatalf("err: %v", err)
		}
		//EOF
		return
	}
	name := scanner.Text()

	fmt.Print("身長を入力してください:\n")

	// Enterまでの一行を読み取る
	if !scanner.Scan() {
		err := scanner.Err()
		if err != nil {
			log.Fatalf("err: %v", err)
		}
		//EOF
		return
	}

	height, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("err: %v", err)
	}

	fmt.Print("体重を入力してください:\n")
	// Enterまでの一行を読み取る
	if !scanner.Scan() {
		err := scanner.Err()
		if err != nil {
			log.Fatalf("err: %v", err)
		}
		// EOF
		return
	}

	weight, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("err: %v", err)
	}
	heightM := float64(height) / 100.0
	bmi := float64(weight) / (heightM * heightM)
	judge := ""
	if bmi >= 25.0 {
		judge = "肥満"
	} else if bmi >= 18.5 {
		judge = "普通体重"
	} else {
		judge = "低体重（痩せ型）"
	}
	fmt.Println("================================")
	fmt.Printf("【診断結果】 %s 様\n", name)
	fmt.Printf("BMI数値: %.2f\n", bmi)
	fmt.Printf("判定: %s\n", judge)
	fmt.Println("================================")
}
