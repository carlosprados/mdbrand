package data

import (
	"strings"

	"github.com/carlosprados/mdbrand/internal/words"
	"gopkg.in/yaml.v3"
)

// DecimalMark is a number as the data wrote it, with the language's decimal
// mark: 24.0 is 24,0 in Spanish, or a Spanish page printed "24.0 W". No
// thousands mark is added, since a year (2025), a postcode (28001) or a serial
// must read as written; grouping is for where it is asked, a column's
// decimals and kpi. This mirrors mdlive's internal/data.
func DecimalMark(s, lang string) string {
	_, dec := words.Separators(lang)
	if dec == "." || strings.Count(s, ".") != 1 || strings.ContainsAny(s, "eE") || !plainNumberRe.MatchString(s) {
		return s
	}
	return strings.Replace(s, ".", dec, 1)
}

// unquoted is a scalar the data wrote bare, so a number in it is a number.
func unquoted(n *yaml.Node) bool {
	return n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 && n.Tag != "!md"
}
