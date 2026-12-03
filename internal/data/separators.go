package data

import (
	"fmt"
	"math/big"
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

// groupedRe is a number written with thousands dots and, maybe, a decimal
// comma: 1.065, 1.333.535, 1.234,5.
var groupedRe = regexp.MustCompile(`^[-+]?\d{1,3}(\.\d{3})+(,\d+)?$`)

var commaDecimalRe = regexp.MustCompile(`^[-+]?\d+,\d+$`)

// groupedColumn is whether a column writes its dots as thousands marks: in a
// language with a decimal comma, one cell says so by a decimal comma or by a
// number with two dots, or a dot and a comma. INE's exports write 1065 as
// 1.065 beside 1.333.535, and a total read the first as one point something,
// exit 0.
func groupedColumn(vals []string, dec string) bool {
	if dec != "," {
		return false
	}
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if commaDecimalRe.MatchString(v) || groupedRe.MatchString(v) && (strings.Count(v, ".") > 1 || strings.Contains(v, ",")) {
			return true
		}
	}
	return false
}

// columnNumber reads one cell of a column: in a grouped column its dots are
// thousands marks and go.
func columnNumber(s, dec string, grouped bool) (*big.Rat, bool) {
	if t := strings.TrimSpace(s); grouped && groupedRe.MatchString(t) {
		s = strings.ReplaceAll(t, ".", "")
	}
	return parseNumber(s, dec)
}

// ambiguous is a spreadsheet's cell that may be a thousand and something or
// one point something, in a column that does not say which. Printed, it is
// left as written; summed, rounded or sorted, it stops the build.
func ambiguous(n *yaml.Node, dec string, grouped bool) bool {
	return dec == "," && !grouped && n.Tag == "!!str" && unquoted(n) && thousandsDot(strings.TrimSpace(n.Value))
}

func ambiguousError(field, v string) error {
	return fmt.Errorf("%s is %q: a thousands dot or a decimal point? The column does not say; write it %s or %s",
		field, v, strings.ReplaceAll(v, ".", ""), strings.Replace(v, ".", ",", 1))
}

// columnValues is every record's text for one field.
func columnValues(recs []record, field string) []string {
	out := make([]string, 0, len(recs))
	for _, r := range recs {
		if c, ok := r.cells[field]; ok {
			out = append(out, deref(c).Value)
		}
	}
	return out
}

// writesGroups is whether a column's cells carry thousands dots themselves.
func writesGroups(vals []string) bool {
	for _, v := range vals {
		if groupedRe.MatchString(strings.TrimSpace(v)) {
			return true
		}
	}
	return false
}
