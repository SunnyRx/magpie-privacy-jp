package detector

import (
	"regexp"
	"strings"
)

// Japan's 0AB-J numbers have a variable-length geographical area code and a
// four-digit subscriber suffix. Generate the allowable grouping pairs instead
// of consuming unbounded runs of digits, spaces and punctuation.
func phonePattern() *regexp.Regexp {
	type layout struct{ area, exchange, local string }
	layouts := []layout{
		{`[5-9]0`, `[1-9][0-9]{3}`, `[0-9]{4}`},
		{`800`, `[0-9]{3}`, `[0-9]{4}`},
		{`(?:120|570)`, `[0-9]{3}`, `[0-9]{3}`},
		{`[36]`, `[0-9]{4}`, `[0-9]{4}`},
		{`[1-9][0-9]`, `[0-9]{3}`, `[0-9]{4}`},
		{`[1-9][0-9]{2}`, `[0-9]{2}`, `[0-9]{4}`},
		{`[1-9][0-9]{3}`, `[0-9]`, `[0-9]{4}`},
	}
	var patterns []string
	for _, f := range layouts {
		const intl = `\+[ ]?81[ -]?(?:\(0\)[ -]?)?`
		const sep = `(?:[ ]?-[ ]?|[ ])`
		head := `(?:0` + f.area + `|` + intl + f.area + `)`
		patterns = append(patterns,
			head+sep+f.exchange+sep+f.local,
			`\(0`+f.area+`\)[ ]?`+f.exchange+sep+`?`+f.local,
			head+`[ ]?\(`+f.exchange+`\)[ ]?`+f.local,
			head+f.exchange+f.local)
	}
	return regexp.MustCompile(strings.Join(patterns, `|`))
}

const (
	inquiryWord  = `お?問い?合わ?せ`
	englishPhone = englishLeft + `(?:tel(?:ephone)?|fax|(?:mobile|cell|phone)(?:[ _-]?(?:no|number))?)`
	phoneWord    = `(?:電話(?:番号?)?|固定電話|携帯(?:電話|番号)?|連絡先|` + inquiryWord + `先|ファックス|フリーダイヤル|` + englishPhone + `)`
)

var (
	phoneRE = phonePattern()
	// The optional 番号 in between would turn お問い合わせ番号 (a ticket
	// number) into a telephone label. Only 問合せ先 can take that suffix.
	phoneWordRE = regexp.MustCompile(`(?i)(?:` + phoneWord + between + `|` + inquiryWord + fieldEnd + valueStart + `)(?:[(\[][ \t]*)?$`)
)

func scanPhones(s string, run int, add emit) {
	if !(run >= 4 && strings.Contains(s, "0")) && !containsOne(s, "+81", "+ 81") {
		return
	}
	for _, m := range phoneRE.FindAllStringIndex(s, -1) {
		a, b := m[0], m[1]
		pre := prefix(s, a)
		if !bounded(s, a, b, phoneWordRE) || otherDocRE.MatchString(pre) {
			continue
		}
		v := s[a:b]
		d := stripSeparators(v)
		international := strings.HasPrefix(d, "+81")
		if international {
			d = "0" + strings.TrimPrefix(strings.TrimPrefix(d, "+81"), "0")
		}
		if len(d) == 10 {
			// Don't reinterpret a truncated mobile or IP number as a landline.
			if strings.Contains("56789", d[1:2]) && d[2] == '0' {
				continue
			}
			service := strings.HasPrefix(d, "0120") || strings.HasPrefix(d, "0570")
			if !service && !international && d == v && !phoneWordRE.MatchString(pre) {
				continue
			}
		}
		if len(d) == 10 || len(d) == 11 {
			add(a, b, labelPhone)
		}
	}
}
