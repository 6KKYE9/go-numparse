package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrEmpty   = errors.New("输入是空的")
	ErrBadNum  = errors.New("数字部分不对")
	ErrBadUnit = errors.New("不认识的单位")
)

// 字节大小。KB=1000，KiB=1024，这俩得分清楚
var sizeUnits = map[string]float64{
	"":    1,
	"b":   1,
	"k":   1000,
	"kb":  1000,
	"m":   1000 * 1000,
	"mb":  1000 * 1000,
	"g":   1000 * 1000 * 1000,
	"gb":  1000 * 1000 * 1000,
	"t":   1e12,
	"tb":  1e12,
	"p":   1e15,
	"pb":  1e15,
	"ki":  1024,
	"kib": 1024,
	"mi":  1 << 20,
	"mib": 1 << 20,
	"gi":  1 << 30,
	"gib": 1 << 30,
	"ti":  1 << 40,
	"tib": 1 << 40,
	"pi":  1 << 50,
	"pib": 1 << 50,
}

// 拆成数字和单位两部分
func splitNumUnit(s string) (float64, string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", ErrEmpty
	}
	// 千分位逗号和下划线都当分隔符去掉
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "_", "")

	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	dot := false
	for i < len(s) {
		c := s[i]
		if c >= '0' && c <= '9' {
			i++
			continue
		}
		if c == '.' && !dot {
			dot = true
			i++
			continue
		}
		break
	}

	numPart := strings.TrimSpace(s[:i])
	unitPart := strings.TrimSpace(s[i:])
	if numPart == "" || numPart == "+" || numPart == "-" || numPart == "." {
		return 0, "", ErrBadNum
	}
	n, err := strconv.ParseFloat(numPart, 64)
	if err != nil {
		return 0, "", ErrBadNum
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, "", ErrBadNum
	}
	return n, unitPart, nil
}

// "1.5GB" -> 字节数
func ParseSize(s string) (int64, error) {
	n, unit, err := splitNumUnit(s)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, errors.New("大小不能是负数")
	}

	u := strings.ToLower(unit)
	// 允许写 "GiB" "gib" "Gib"，也允许 "1.5 GB" 带空格
	mul, ok := sizeUnits[u]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrBadUnit, unit)
	}

	v := n * mul
	// float64 到 int64 溢出的话会变成一个负数或者乱值，得挡住
	if v > float64(math.MaxInt64) {
		return 0, errors.New("数字太大了，超出 int64 范围")
	}
	return int64(v), nil
}

// 字节数转成人看的，二进制单位
func FormatSize(n int64) string {
	return formatWith(n, 1024, []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"})
}

// 十进制单位版本，硬盘厂商用的那种
func FormatSizeSI(n int64) string {
	return formatWith(n, 1000, []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"})
}

func formatWith(n int64, base float64, units []string) string {
	neg := n < 0
	f := float64(n)
	if neg {
		f = -f
	}
	i := 0
	for f >= base && i < len(units)-1 {
		f /= base
		i++
	}
	if neg {
		f = -f
	}
	if i == 0 {
		return fmt.Sprintf("%d %s", n, units[0])
	}
	// 整数就不带小数点了，看着清爽
	if f == math.Trunc(f) {
		return fmt.Sprintf("%.0f %s", f, units[i])
	}
	return fmt.Sprintf("%.2f %s", f, units[i])
}

// 中文和常用后缀的数量单位
var countUnits = map[string]float64{
	"":  1,
	"k": 1e3, "千": 1e3,
	"w": 1e4, "万": 1e4,
	"m": 1e6,
	"b": 1e9,
	"亿": 1e8,
}

// "1.5万" "3.2k" -> 数值
func ParseCount(s string) (float64, error) {
	n, unit, err := splitNumUnit(s)
	if err != nil {
		return 0, err
	}
	u := strings.ToLower(unit)
	mul, ok := countUnits[u]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrBadUnit, unit)
	}
	return n * mul, nil
}

func FormatCount(f float64) string {
	abs := math.Abs(f)
	switch {
	case abs >= 1e8:
		return trimZero(f/1e8) + "亿"
	case abs >= 1e4:
		return trimZero(f/1e4) + "万"
	case abs >= 1e3:
		return trimZero(f/1e3) + "k"
	}
	return trimZero(f)
}

func trimZero(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}

// 时长单位，标准库的 ParseDuration 不支持 d 和 w
var durUnits = map[string]float64{
	"":   1, // 没写单位的裸数字当秒
	"ns": 1e-9,
	"us": 1e-6, "µs": 1e-6,
	"ms": 1e-3,
	"s":  1, "sec": 1, "秒": 1,
	"m": 60, "min": 60, "分": 60, "分钟": 60,
	"h": 3600, "hr": 3600, "小时": 3600,
	"d": 86400, "day": 86400, "天": 86400,
	"w": 604800, "week": 604800, "周": 604800,
}

// "2d3h" "1周" -> 秒数。支持多段拼接
func ParseDuration(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}

	total := 0.0
	rest := s
	segments := 0
	for rest != "" {
		n, unit, err := splitNumUnit(rest)
		if err != nil {
			return 0, err
		}
		// 单位取到下一个数字之前为止，剩下的继续解析
		cut := len(unit)
		for i := 0; i < len(unit); i++ {
			c := unit[i]
			if (c >= '0' && c <= '9') || c == '.' || c == '+' || c == '-' {
				cut = i
				break
			}
		}
		u := strings.ToLower(strings.TrimSpace(unit[:cut]))
		mul, ok := durUnits[u]
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrBadUnit, unit[:cut])
		}
		total += n * mul
		segments++
		rest = strings.TrimSpace(unit[cut:])
		// 保险，防止某种输入让 rest 不缩短导致死循环
		if segments > 32 {
			return 0, errors.New("时长段数太多了")
		}
	}
	return total, nil
}

// 秒数转成人看的
func FormatDuration(sec float64) string {
	neg := sec < 0
	if neg {
		sec = -sec
	}
	if sec == 0 {
		return "0秒"
	}
	if sec < 1 {
		return trimZero(sec*1000) + "毫秒"
	}

	var sb strings.Builder
	if neg {
		sb.WriteByte('-')
	}
	left := int64(sec)
	for _, u := range []struct {
		n    int64
		name string
	}{
		{604800, "周"}, {86400, "天"}, {3600, "小时"}, {60, "分"}, {1, "秒"},
	} {
		if left >= u.n {
			fmt.Fprintf(&sb, "%d%s", left/u.n, u.name)
			left %= u.n
		}
	}
	return sb.String()
}
