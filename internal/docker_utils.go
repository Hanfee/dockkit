package internal

import (
	"bytes"
	"fmt"
	"strings"
)

func trimImageID(id string) string {
	if strings.HasPrefix(id, "sha256:") {
		return id[7:19] // 取前 12 位
	}
	return id
}

func parseRepoTag(full string) (string, string) {
	parts := strings.Split(full, ":")
	if len(parts) >= 2 {
		return strings.Join(parts[:len(parts)-1], ":"), parts[len(parts)-1]
	}
	return full, "latest"
}

func byteCountDecimal(b int64) string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "kMGTPE"[exp])
}
func printBorder(widths []int) {
	var buf bytes.Buffer
	buf.WriteString("+")
	for _, w := range widths {
		buf.WriteString(strings.Repeat("-", w))
		buf.WriteString("+")
	}
	fmt.Println(buf.String())
}

func printRow(widths []int, columns []string) {
	var buf bytes.Buffer
	buf.WriteString("|")
	for i, col := range columns {
		format := fmt.Sprintf(" %%-%ds |", widths[i]-1)
		buf.WriteString(fmt.Sprintf(format, truncateString(col, widths[i]-2)))
	}
	fmt.Println(buf.String())
}

func truncateString(str string, maxWidth int) string {
	if len(str) <= maxWidth {
		return str
	}
	return str[:maxWidth-1] + "…"
}
