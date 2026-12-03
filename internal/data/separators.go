package data

import (
	"regexp"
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
	if dec == "." || strings.Count(s, ".") != 1 || strings.ContainsAny(s, "eE") || !plainNumberRe.MatchString(s) || thousandsDot(s) {
		return s
	}
	return strings.Replace(s, ".", dec, 1)
}

// thousandsDotRe is a number whose one dot may be a thousands mark: 1 to 3
// digits, not starting with 0, then exactly 3. INE's CSVs write 1065 votes as
// 1.065, and a decimal comma made it 1,065 — another number, exit 0. Such a
// value prints as written, as it did before the decimal mark; 0.192 and 24.0
// cannot be thousands and still take the mark.
var thousandsDotRe = regexp.MustCompile(`^[-+]?[1-9]\d{0,2}\.\d{3}$`)

func thousandsDot(s string) bool { return thousandsDotRe.MatchString(s) }

// unquoted is a scalar the data wrote bare, so a number in it is a number.
func unquoted(n *yaml.Node) bool {
	return n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 && n.Tag != "!md"
}
