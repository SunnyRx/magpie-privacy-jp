package detector

import (
	"regexp"
	"strings"
)

// These patterns are shared by the name, address and plate scanners.
const jpSeparator = `(?:[ \t]*(?:["']?[ \t]*[:=]|[】\]」])[ \t]*["'「]?|[ \t]+)`

var (
	jpAnchor     = regexp.MustCompile(`(?P<prefecture>` + jpPrefecture + `)|(?P<address>` + jpAddrField + `)|` + jpNameField)
	jpFieldSep   = regexp.MustCompile(`^` + jpSeparator)
	jpOtherField = regexp.MustCompile(`(?i:電話|携帯|氏名|名前|宛名|住所|連絡先|郵便|メール|フリガナ|ふりがな|ナンバー|車両|生年月日|性別|年齢|FAX|TEL|PHONE|EMAIL)`)
)

func hasTextHint(in *scanInput, run int) bool {
	return nameHints.matches(in) || run > 0 && (addressHints.matches(in) || hasPlateHint(in.text, run))
}

// All offsets are byte offsets in the normalized input. Match strong anchors
// first, then inspect a bounded window so repeated bad fields stay cheap.
func scanText(s string, add emit) {
	for pos := 0; pos < len(s); {
		m := jpAnchor.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		left, right := pos+m[0], pos+m[1]
		pos = right
		if prefecture, _ := capture(jpAnchor, m, "prefecture"); prefecture >= 0 {
			if n := jpAddressLen(s[right:min(len(s), right+300)], false); n > 0 {
				pos = right + n
				add(left, pos, labelAddress)
			}
			continue
		}

		address, _ := capture(jpAnchor, m, "address")
		field := s[left:right]
		tail := s[right:min(len(s), right+320)]
		sep := jpFieldSep.FindString(tail)
		if sep == "" && address >= 0 && strings.HasPrefix(tail, "は") {
			sep = "は"
		}
		if sep == "" {
			continue
		}
		start := right + len(sep)
		value := tail[len(sep):]
		var n int
		var label string
		switch {
		case address >= 0:
			pref := jpPrefStart.FindString(value)
			if a := jpAddressLen(value[len(pref):], true); a > 0 {
				n, label = len(pref)+a, labelAddress
			}
		case jpNameContext(s[:left], field, sep):
			n, label = jpNameLen(value, field), labelName
		}
		if n > 0 {
			pos = start + n
			add(start, pos, label)
		}
	}
	scanPlates(s, add)
}
