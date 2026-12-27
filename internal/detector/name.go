package detector

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const jpNameField = `(?:(?:ご?氏名|お?名前|本名)(?:\((?:フリガナ|ふりがな|カナ|かな)\)|カナ|かな)?|フリガナ|ふりがな)`

var (
	nameHints   = exactHints(jpNameField)
	jpSurname   = regexp.MustCompile(`^[\p{Han}々ヶ]{1,4}$`)
	jpGiven     = regexp.MustCompile(`^(?:[\p{Han}々ヶ]{1,4}|[ぁ-ん]{2,5}|[ァ-ヶー]{2,6})$`)
	jpFullName  = regexp.MustCompile(`^(?:[\p{Han}々ヶ]{2,6}|[\p{Han}々ヶ]{1,4}[ぁ-ん]{2,5})$`)
	jpReading   = regexp.MustCompile(`^(?:[ァ-ヶー・]{2,16}|[ぁ-んー・]{2,16}|[ｦ-ﾟ･]{2,20})$`)
	jpNameToken = regexp.MustCompile(`^[\p{Han}々ぁ-んァ-ヶー・ｦ-ﾟ･]+`)
	jpNonName   = regexp.MustCompile(`(?:不明|名無し|未設定|未入力|未記入|未登録|非公開|匿名|入力|必須|任意|主人公|勇者|魔王|登場人物|株式会社|有限会社|合同会社|キャラ|プレイヤー|テスト|カタカナ|ひらがな|です$|ます$|ください$)`)
)

func jpNameContext(before, field, sep string) bool {
	if field == "名前" && strings.TrimSpace(sep) == "" {
		return false
	}
	prev, _ := utf8.DecodeLastRuneInString(before)
	if unicode.IsLetter(prev) || prev == '_' || prev == 'ー' {
		return strings.HasSuffix(before, "号室") || strings.HasSuffix(before, "号")
	}
	return true
}

func jpNameLen(s, field string) int {
	reading := strings.ContainsAny(field, "カナかなフリふり")
	first := jpNameToken.FindString(s)
	if first == "" || jpNonName.MatchString(first) || jpOtherField.MatchString(first) {
		return 0
	}
	rest := strings.TrimLeft(s[len(first):], " \t")
	if len(first)+len(rest) < len(s) {
		second := jpNameToken.FindString(rest)
		after := strings.TrimLeft(rest[len(second):], " \t")
		if second != "" && !strings.HasPrefix(after, ":") && !strings.HasPrefix(after, "=") &&
			!jpNonName.MatchString(second) && !jpOtherField.MatchString(second) {
			second = strings.TrimSuffix(second, "様")
			if reading && jpReading.MatchString(first) && jpReading.MatchString(second) ||
				!reading && jpSurname.MatchString(first) && jpGiven.MatchString(second) {
				return len(s) - len(rest) + len(second)
			}
		}
	}
	first = strings.TrimSuffix(first, "様")
	if reading && jpReading.MatchString(first) || !reading && jpFullName.MatchString(first) {
		return len(first)
	}
	return 0
}
