package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const usage = `go-numparse - 人类可读的数字、大小、时长互转

用法:
  go-numparse size <大小>       "1.5GiB" 转成字节数
  go-numparse hsize <字节数>    字节数转成人看的
  go-numparse count <数量>      "1.5万" "3.2k" 转成数值
  go-numparse hcount <数值>     数值转成 万/亿/k
  go-numparse dur <时长>        "2d3h" "1周" 转成秒数
  go-numparse hdur <秒数>       秒数转成人看的
  go-numparse sum               从标准输入按行读大小，累加

例子:
  go-numparse size 1.5GiB
  go-numparse hsize 1610612736
  go-numparse count 1.5万
  go-numparse dur 2d3h30m
  go-numparse hdur 185400
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "size":
		err = runSize(os.Args[2:])
	case "hsize":
		err = runHSize(os.Args[2:])
	case "count":
		err = runCount(os.Args[2:])
	case "hcount":
		err = runHCount(os.Args[2:])
	case "dur":
		err = runDur(os.Args[2:])
	case "hdur":
		err = runHDur(os.Args[2:])
	case "sum":
		err = runSum()
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "不认识的命令: %s\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "出错:", err)
		os.Exit(1)
	}
}

func need1(args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("需要一个参数")
	}
	return args[0], nil
}

func runSize(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	n, err := ParseSize(s)
	if err != nil {
		return err
	}
	fmt.Println(n)
	return nil
}

func runHSize(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		return fmt.Errorf("要是个整数: %s", s)
	}
	fmt.Printf("%s  (十进制 %s)\n", FormatSize(n), FormatSizeSI(n))
	return nil
}

func runCount(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	f, err := ParseCount(s)
	if err != nil {
		return err
	}
	fmt.Println(trimZero(f))
	return nil
}

func runHCount(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	if err != nil {
		return fmt.Errorf("要是个数字: %s", s)
	}
	fmt.Println(FormatCount(f))
	return nil
}

func runDur(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	sec, err := ParseDuration(s)
	if err != nil {
		return err
	}
	fmt.Printf("%s 秒  (%s)\n", trimZero(sec), FormatDuration(sec))
	return nil
}

func runHDur(args []string) error {
	s, err := need1(args)
	if err != nil {
		return err
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("要是个数字: %s", s)
	}
	fmt.Println(FormatDuration(f))
	return nil
}

func runSum() error {
	sc := bufio.NewScanner(os.Stdin)
	var total int64
	lines, bad := 0, 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		n, err := ParseSize(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "跳过 %q: %v\n", line, err)
			bad++
			continue
		}
		// 加之前先看会不会溢出
		if total > 0 && n > 0 && total+n < 0 {
			return fmt.Errorf("累加溢出了，已累计 %s", FormatSize(total))
		}
		total += n
		lines++
	}
	if err := sc.Err(); err != nil {
		return err
	}
	fmt.Printf("%d 字节  =  %s  (十进制 %s)\n", total, FormatSize(total), FormatSizeSI(total))
	fmt.Fprintf(os.Stderr, "共 %d 行，跳过 %d 行\n", lines, bad)
	return nil
}
