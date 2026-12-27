package detector

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Modern three-character class code, permitted kana and a four-position
// serial. Smaller serials use leading centered dots on Japanese plates.
const (
	jpCarField  = `(?:ナンバープレート|車両番号|車両ナンバー|車のナンバー|登録車両番号|車番)`
	jpPlateKana = `あいうえかきくけこさすせそたちつてとなにぬねのはひふほまみむめもやゆよらりるれろわを`
	jpPlateBody = `[0-9][0-9ACFHKLMPXY]{2}[ \t]*[` + jpPlateKana + `][ \t]*(?:[1-9][0-9]-?[0-9]{2}|・[1-9][0-9]{2}|・・[1-9][0-9]|・・・[1-9])`
)

var (
	jpPlateNumber = regexp.MustCompile(jpPlateBody)
	jpFieldPlate  = regexp.MustCompile(jpCarField + jpSeparator + `(?P<region>[\p{Han}ぁ-んヶ]{1,4})[ \t]*$`)
	jpPlateArea   = regexp.MustCompile(`(?:札幌|函館|旭川|室蘭|苫小牧|釧路|知床|帯広|北見|十勝|青森|八戸|弘前|岩手|盛岡|平泉|宮城|仙台|秋田|山形|庄内|福島|会津|郡山|いわき|白河|水戸|土浦|つくば|宇都宮|とちぎ|那須|日光|群馬|高崎|前橋|大宮|熊谷|春日部|所沢|川越|川口|越谷|千葉|習志野|袖ヶ浦|野田|成田|柏|松戸|市川|船橋|市原|品川|練馬|足立|八王子|多摩|世田谷|杉並|江東|葛飾|板橋|横浜|川崎|湘南|相模|新潟|長岡|上越|富山|石川|金沢|福井|長野|松本|諏訪|南信州|山梨|富士山|岐阜|飛騨|静岡|沼津|浜松|伊豆|名古屋|豊橋|三河|尾張小牧|豊田|岡崎|一宮|春日井|三重|鈴鹿|四日市|伊勢志摩|滋賀|京都|大阪|なにわ|和泉|堺|神戸|姫路|奈良|飛鳥|和歌山|鳥取|島根|出雲|岡山|倉敷|広島|福山|山口|下関|徳島|香川|高松|愛媛|高知|福岡|北九州|久留米|筑豊|佐賀|長崎|佐世保|熊本|大分|宮崎|鹿児島|奄美|沖縄)[ \t]*$`)
)

func hasPlateHint(s string, run int) bool {
	if run < 2 && !strings.Contains(s, "・") {
		return false
	}
	// Avoid searching the kana set for every byte of ASCII code and logs.
	for _, r := range s {
		if r >= utf8.RuneSelf && strings.ContainsRune(jpPlateKana, r) {
			return true
		}
	}
	return false
}

func jpPlateEnd(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return !asciiIdent(r) && r != '-' && r != '・'
}

// A standalone number needs a recognized registration area. Look back
// only after seeing the full classification, kana and serial number.
func scanPlates(s string, add emit) {
	for pos := 0; pos < len(s); {
		m := jpPlateNumber.FindStringIndex(s[pos:])
		if m == nil {
			break
		}
		start, end := pos+m[0], pos+m[1]
		pos = end
		if !jpPlateEnd(s[end:]) {
			continue
		}
		before := s[max(0, start-96):start]
		if field := jpFieldPlate.FindStringSubmatchIndex(before); field != nil {
			region, _ := capture(jpFieldPlate, field, "region")
			add(start-len(before)+region, end, labelPlate)
			continue
		}
		region := jpPlateArea.FindString(s[max(0, start-32):start])
		if region == "" {
			continue
		}
		start -= len(region)
		prev, _ := utf8.DecodeLastRuneInString(s[:start])
		if !unicode.Is(unicode.Han, prev) && !asciiIdent(prev) {
			add(start, end, labelPlate)
		}
	}
}
