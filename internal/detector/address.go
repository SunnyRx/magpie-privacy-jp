package detector

import (
	"regexp"
	"strings"
)

// Require a municipality/ward and a separate town. With an address field
// the prefecture or municipality can be omitted. Kana such as みなとみらい
// occur in actual place names, but avoid taking a sentence for a town.
const (
	jpPrefecture = `(?:北海道|東京都|大阪府|京都府|(?:青森|岩手|宮城|秋田|山形|福島|茨城|栃木|群馬|埼玉|千葉|神奈川|新潟|富山|石川|福井|山梨|長野|岐阜|静岡|愛知|三重|滋賀|兵庫|奈良|和歌山|鳥取|島根|岡山|広島|山口|徳島|香川|愛媛|高知|福岡|佐賀|長崎|熊本|大分|宮崎|鹿児島|沖縄)県)`
	jpAddrField  = `(?:住所|所在地|送付先|配送先|送り先|お届け先|宛先)`
	jpPlace      = `[\p{Han}々ぁ-んァ-ヶー]+`
)

var (
	addressHints   = exactHints(jpPrefecture + `|` + jpAddrField)
	jpPrefStart    = regexp.MustCompile(`^` + jpPrefecture)
	jpTown         = regexp.MustCompile(`^(?:` + jpPlace + `市[ \t]*` + jpPlace + `区|` + jpPlace + `郡[ \t]*` + jpPlace + `[町村]|` + jpPlace + `[市区])[ \t]*(?P<town>` + jpPlace + `)[ \t]*[0-9]`)
	jpShortTown    = regexp.MustCompile(`^(?P<town>` + jpPlace + `)[ \t]*[0-9]`)
	jpProse        = regexp.MustCompile(`(?:に|へ|で|を|は|です|から|まで|観光|旅行|ホテル|記念日|開催|駅前集合|コード|バージョン)`)
	jpGrid         = regexp.MustCompile(`^[0-9]{1,2}条[東西南北]`)
	jpLot          = regexp.MustCompile(`^(?:[1-9][0-9]{0,3}丁目[ \t]*)?[1-9][0-9]{0,4}(?:番地?(?:の?[0-9]{1,5}号?)?|(?:-[0-9]{1,5}){1,3}号?|号)`)
	jpYear         = regexp.MustCompile(`^(?:19|20)[0-9]{2}-[0-9]{1,2}-[0-9]{1,2}(?:[^0-9]|$)`)
	jpBuilding     = regexp.MustCompile(`^(?:[\p{Han}々ヶァ-ヴーA-Za-z・]+?)?(?:マンション|アパート|レジデンス|コーポ|ハイツ|ビル|タワー|荘|メゾン|テラス|ハウス|パレス|ガーデン|ヒルズ|プラザ)(?:[A-Z]棟)?`)
	jpRoom         = regexp.MustCompile(`^(?:[\p{Han}々ァ-ヶーA-Za-z・]+[ \t]*)?(?:[A-Z0-9]棟[ \t]*)?(?P<number>[0-9]{1,4})(?P<unit>号室|階|F|号)?`)
	jpBuildingHint = regexp.MustCompile(`[ァ-ヶ]|棟|ビル|荘|館|住宅`)
)

func jpAddressLen(s string, field bool) int {
	v := strings.TrimLeft(s, " \t")
	locality := v[:min(132, len(v))]
	pattern := jpTown
	m := pattern.FindStringSubmatchIndex(locality)
	if m == nil && field {
		pattern = jpShortTown
		m = pattern.FindStringSubmatchIndex(locality)
	}
	if m == nil || jpProse.MatchString(locality[:m[1]]) {
		return 0
	}
	start, end := capture(pattern, m, "town")
	town := locality[start:end]
	if strings.HasSuffix(town, "区") || strings.HasSuffix(town, "市") {
		return 0
	}
	v = v[m[1]-1:] // keep the first digit
	if grid := jpGrid.FindString(v); grid != "" {
		v = v[len(grid):]
	}
	lot := jpLot.FindString(v)
	if lot == "" || jpYear.MatchString(v) {
		return 0
	}
	v = v[len(lot):]
	if jpContinuesNumber(v) || strings.HasPrefix(v, "線") || strings.HasPrefix(v, "出口") {
		return 0
	}
	base := len(s) - len(v)
	rest := strings.TrimLeft(v, " \t")
	room := jpRoom.FindStringSubmatchIndex(rest)
	if room != nil && !jpOtherField.MatchString(rest[:room[1]]) && !jpContinuesNumber(rest[room[1]:]) {
		// Bare room numbers need a building name. Never append a phone or
		// another arbitrary number separated only by a space.
		number, end := capture(jpRoom, room, "number")
		unit, _ := capture(jpRoom, room, "unit")
		if unit >= 0 || (end-number >= 3 && jpBuildingHint.MatchString(rest[:number])) {
			return len(s) - len(rest) + room[1]
		}
	}
	if b := jpBuilding.FindString(rest); b != "" && !jpOtherField.MatchString(b) {
		return len(s) - len(rest) + len(b)
	}
	return base
}

func jpContinuesNumber(s string) bool {
	return len(s) > 0 && (s[0] == '-' || decimal(s[0]))
}
