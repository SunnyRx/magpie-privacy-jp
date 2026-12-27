package detector

import "strings"

// Require a separator so instructions like 銀行名を入力して銀行名：空想銀行
// cannot consume the next field label before the value is checked.
const bankSeparator = `(?:` + fieldEnd + `(?:[はが][ \t]*)?` + assignment +
	`|` + fieldEnd + `[はが]|[ \t]*` + fieldClose + `{1,3}|[ \t]+)` + valueOpen

const transferBankKey = "振込先銀行"

var bankName = fieldWithSeparator(labelBank, `銀行名|金融機関名|支店名|`+transferBankKey,
	bankSeparator,
	`[\p{Han}\p{Katakana}\p{Hiragana}A-Za-z0-9ー・]{1,26}?(?:信用金庫|信用組合|労働金庫|信託銀行|銀行|支店|本店|出張所|農協)`,
	acceptBankName,
)

func acceptBankName(value, tail string) bool {
	if strings.HasPrefix(tail, "名") {
		return false
	}
	return !strings.HasPrefix(value, "・") && !strings.HasPrefix(value, "を") &&
		!containsOne(value, transferBankKey, "入力", "記入", "確認", "または", "および")
}

// A rejected name may include the next label. Only the unanchored Japanese
// bank keys can safely restart on a substring without changing ^ semantics.
func scanBankNames(in *scanInput, add emit) {
	if !bankName.hints.matches(in) {
		return
	}
	s := in.text
	for pos := 0; pos < len(s); {
		match := bankName.re.FindStringSubmatchIndex(s[pos:])
		if match == nil {
			return
		}
		start, end := capture(bankName.re, match, "value")
		if bankName.addValue(s, pos+start, pos+end, add) {
			pos += match[1]
		} else {
			pos += start // The required label and separator guarantee progress.
		}
	}
}
