package main

import (
	"errors"
	"math"
	"testing"
)

func TestParseSizeBasic(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"0", 0},
		{"100", 100},
		{"100B", 100},
		{"1KB", 1000},
		{"1KiB", 1024},
		{"1MB", 1000 * 1000},
		{"1MiB", 1 << 20},
		{"1GB", 1e9},
		{"1GiB", 1 << 30},
		{"1.5GiB", 1610612736},
		{"2TiB", 2 << 40},
	}
	for _, c := range cases {
		got, err := ParseSize(c.in)
		if err != nil {
			t.Errorf("%q 报错: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q 该是 %d，得到 %d", c.in, c.want, got)
		}
	}
}

// KB 和 KiB 是两码事，不能混
func TestSizeSIvsBinary(t *testing.T) {
	kb, _ := ParseSize("1KB")
	kib, _ := ParseSize("1KiB")
	if kb == kib {
		t.Error("KB 和 KiB 不该相等")
	}
	if kb != 1000 || kib != 1024 {
		t.Errorf("KB=%d KiB=%d", kb, kib)
	}
}

// 大小写、空格、千分位都得容忍
func TestSizeTolerant(t *testing.T) {
	for _, s := range []string{"1gib", "1GIB", "1 GiB", "1  GiB ", "1_073_741_824"} {
		got, err := ParseSize(s)
		if err != nil {
			t.Errorf("%q 报错: %v", s, err)
			continue
		}
		if got != 1<<30 {
			t.Errorf("%q 该是 %d，得到 %d", s, int64(1)<<30, got)
		}
	}
	if got, _ := ParseSize("1,024"); got != 1024 {
		t.Errorf("千分位逗号该被忽略，得到 %d", got)
	}
}

func TestParseSizeBad(t *testing.T) {
	for _, s := range []string{"", "  ", "abc", "GB", "1XB", "1.2.3GB", "-5MB"} {
		if _, err := ParseSize(s); err == nil {
			t.Errorf("%q 该报错", s)
		}
	}
}

// 溢出得挡住，不然 int64 转换会得到一个乱值
func TestParseSizeOverflow(t *testing.T) {
	if _, err := ParseSize("99999999PiB"); err == nil {
		t.Error("超大数值该报溢出错误")
	}
	// 挨着上限的正常值不该被误杀
	if _, err := ParseSize("8000PB"); err != nil {
		t.Errorf("这个值还在范围内不该报错: %v", err)
	}
}

func TestErrorIs(t *testing.T) {
	_, err := ParseSize("1XB")
	if !errors.Is(err, ErrBadUnit) {
		t.Errorf("该能识别出是单位错误: %v", err)
	}
	_, err = ParseSize("")
	if !errors.Is(err, ErrEmpty) {
		t.Errorf("该能识别出是空输入: %v", err)
	}
}

func TestFormatSize(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1 KiB"},
		{1536, "1.50 KiB"},
		{1 << 20, "1 MiB"},
		{1610612736, "1.50 GiB"},
	}
	for _, c := range cases {
		if got := FormatSize(c.in); got != c.want {
			t.Errorf("%d 该格式化成 %q，得到 %q", c.in, c.want, got)
		}
	}
}

func TestFormatSizeNegative(t *testing.T) {
	if got := FormatSize(-2048); got != "-2 KiB" {
		t.Errorf("负数该是 -2 KiB，得到 %q", got)
	}
}

// 转来转去要能对上
func TestSizeRoundTrip(t *testing.T) {
	for _, n := range []int64{0, 1, 1023, 1024, 1 << 30, 1610612736} {
		s := FormatSize(n)
		back, err := ParseSize(s)
		if err != nil {
			t.Errorf("%q 转不回去: %v", s, err)
			continue
		}
		// 格式化留了两位小数，允许千分之一的误差
		diff := math.Abs(float64(back - n))
		if n > 0 && diff/float64(n) > 0.01 {
			t.Errorf("%d -> %q -> %d，差太多了", n, s, back)
		}
	}
}

func TestParseCount(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"100", 100},
		{"1k", 1000},
		{"3.2K", 3200},
		{"1万", 10000},
		{"1.5万", 15000},
		{"2亿", 2e8},
		{"1千", 1000},
		{"5m", 5e6},
	}
	for _, c := range cases {
		got, err := ParseCount(c.in)
		if err != nil {
			t.Errorf("%q 报错: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q 该是 %v，得到 %v", c.in, c.want, got)
		}
	}
}

func TestFormatCount(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{100, "100"},
		{1500, "1.5k"},
		{15000, "1.5万"},
		{100000000, "1亿"},
		{250000000, "2.5亿"},
		{0, "0"},
	}
	for _, c := range cases {
		if got := FormatCount(c.in); got != c.want {
			t.Errorf("%v 该是 %q，得到 %q", c.in, c.want, got)
		}
	}
}

func TestFormatCountNegative(t *testing.T) {
	if got := FormatCount(-15000); got != "-1.5万" {
		t.Errorf("负数该是 -1.5万，得到 %q", got)
	}
}

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"30s", 30},
		{"5m", 300},
		{"2h", 7200},
		{"1d", 86400},
		{"1w", 604800},
		{"1天", 86400},
		{"1周", 604800},
		{"500ms", 0.5},
		{"2d3h", 2*86400 + 3*3600},
		{"1h30m", 5400},
		{"1d2h3m4s", 86400 + 7200 + 180 + 4},
		{"1.5h", 5400},
	}
	for _, c := range cases {
		got, err := ParseDuration(c.in)
		if err != nil {
			t.Errorf("%q 报错: %v", c.in, err)
			continue
		}
		if math.Abs(got-c.want) > 1e-6 {
			t.Errorf("%q 该是 %v 秒，得到 %v", c.in, c.want, got)
		}
	}
}

// 标准库不支持 d 和 w，这是这个工具存在的理由之一
func TestDurationSupportsDayWeek(t *testing.T) {
	if _, err := ParseDuration("3d"); err != nil {
		t.Errorf("d 该支持: %v", err)
	}
	if _, err := ParseDuration("2w"); err != nil {
		t.Errorf("w 该支持: %v", err)
	}
}

func TestParseDurationBad(t *testing.T) {
	for _, s := range []string{"", "abc", "5x", "d", "1h2x"} {
		if _, err := ParseDuration(s); err == nil {
			t.Errorf("%q 该报错", s)
		}
	}
}

// 没有单位的裸数字在 dur 里不该被当成秒静默通过？这里约定是当秒，测一下确实如此
func TestDurationBareNumber(t *testing.T) {
	got, err := ParseDuration("90")
	if err != nil {
		t.Fatal(err)
	}
	if got != 90 {
		t.Errorf("裸数字该当秒，得到 %v", got)
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0秒"},
		{30, "30秒"},
		{90, "1分30秒"},
		{3600, "1小时"},
		{3661, "1小时1分1秒"},
		{86400, "1天"},
		{604800, "1周"},
		{0.5, "500毫秒"},
	}
	for _, c := range cases {
		if got := FormatDuration(c.in); got != c.want {
			t.Errorf("%v 该是 %q，得到 %q", c.in, c.want, got)
		}
	}
}

func TestDurationRoundTrip(t *testing.T) {
	for _, sec := range []float64{30, 90, 3661, 86400, 90061} {
		s := FormatDuration(sec)
		back, err := ParseDuration(s)
		if err != nil {
			t.Errorf("%q 转不回去: %v", s, err)
			continue
		}
		if math.Abs(back-sec) > 1 {
			t.Errorf("%v -> %q -> %v", sec, s, back)
		}
	}
}

func TestTrimZero(t *testing.T) {
	if trimZero(1.50) != "1.5" {
		t.Errorf("该去掉尾零: %q", trimZero(1.50))
	}
	if trimZero(2.00) != "2" {
		t.Errorf("整数该不带小数点: %q", trimZero(2.00))
	}
	if trimZero(0) != "0" {
		t.Errorf("零该是 0: %q", trimZero(0))
	}
}
