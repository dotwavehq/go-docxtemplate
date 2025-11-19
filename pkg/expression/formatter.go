package expression

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ToString formats a value based on a pattern.
func ToString(val any, format string) string {
	if val == nil {
		return ""
	}

	var f float64
	isNumber := false

	switch v := val.(type) {
	case float64:
		f = v
		isNumber = true
	case float32:
		f = float64(v)
		isNumber = true
	case int:
		f = float64(v)
		isNumber = true
	case int64:
		f = float64(v)
		isNumber = true
	case int32:
		f = float64(v)
		isNumber = true
	}

	if !isNumber || format == "" {
		return fmt.Sprintf("%v", val)
	}

	format = strings.TrimSpace(format)

	if strings.Contains(format, "%") && !strings.Contains(format, "#") && !strings.Contains(format, "0") {
		return fmt.Sprintf(format, f)
	}

	return formatGeneric(f, format)
}

func formatGeneric(n float64, pattern string) string {
	re := regexp.MustCompile(`^([^#0]*)([#0.,]+)([^#0]*)$`)
	matches := re.FindStringSubmatch(pattern)

	if len(matches) < 4 {
		return fmt.Sprintf("%f", n)
	}

	prefix := matches[1]
	mask := matches[2]
	suffix := matches[3]

	decSep := ""
	thouSep := ""
	decimals := 0

	lastDot := strings.LastIndex(mask, ".")
	lastComma := strings.LastIndex(mask, ",")

	idxDec := -1

	if lastDot > lastComma {
		idxDec = lastDot
		decSep = "."
	} else if lastComma > lastDot {
		idxDec = lastComma
		decSep = ","
	}

	if idxDec != -1 {
		decimals = len(mask) - 1 - idxDec

		if decSep == "." && strings.Contains(mask, ",") {
			thouSep = ","
		} else if decSep == "," && strings.Contains(mask, ".") {
			thouSep = "."
		} else if strings.Contains(mask, " ") {
		}
	} else {
		decimals = 0
		if strings.Contains(mask, ",") {
			thouSep = ","
		} else if strings.Contains(mask, ".") {
			thouSep = "."
		}
	}

	formattedNum := formatNumber(n, decimals, decSep, thouSep)

	return prefix + formattedNum + suffix
}

func formatNumber(n float64, decimals int, decSep, thouSep string) string {
	pow := math.Pow(10, float64(decimals))
	n = math.Round(n*pow) / pow

	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	s := fmt.Sprintf("%.*f", decimals, n)
	parts := strings.Split(s, ".")
	integerPart := parts[0]
	decimalPart := ""
	if len(parts) > 1 {
		decimalPart = parts[1]
	}

	var withThousands strings.Builder
	if thouSep != "" {
		length := len(integerPart)
		for i, char := range integerPart {
			if i > 0 && (length-i)%3 == 0 {
				withThousands.WriteString(thouSep)
			}
			withThousands.WriteRune(char)
		}
	} else {
		withThousands.WriteString(integerPart)
	}

	res := sign + withThousands.String()
	if decimals > 0 {
		res += decSep + decimalPart
	}

	return res
}

func isPatternChar(r rune) bool {
	return r == '0' || r == '#' || r == '.' || r == ','
}
