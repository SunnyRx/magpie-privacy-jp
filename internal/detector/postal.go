package detector

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	postalBeforeMax = 96
	postalAfterMax  = 64
)

var (
	postalShapeRE = regexp.MustCompile(`[0-9]{3}-[0-9]{4}`)

	postalPhonePrefixRE = regexp.MustCompile(`(?i)(?:` +
		`\(\+?[0-9]{2,5}\)[ \t]*|` +
		`(?:^|[^0-9A-Za-z_.-])(?:\+?1[ \t.-]+)?[2-9][0-9]{2}[ \t]+|` +
		`\+[0-9]{1,3}[ \t.-]+(?:\(0\)[ \t.-]?)?(?:[0-9]{1,4}[ \t.-]+)?|` +
		`[0-9]{2,4}\.|` +
		`(?:^|[^A-Za-z])(?:call|dial|ext\.?|extension|内線)[ \t:#]*` +
		`)$`)

	postalPhoneWordRE = regexp.MustCompile(`(?i)(?:電話(?:番号?)?|固定電話|携帯(?:電話|番号)?|ファックス|フリーダイヤル|` + englishPhone + `)` + between + `(?:[(\[][ \t]*)?$`)

	postalRangePrefixRE = regexp.MustCompile(`(?i)(?:` +
		`(?:^|[^A-Za-z])(?:lines?|rows?|cols?|columns?|pages?|pp\.?|p\.|range|ports?|steps?|frames?|offsets?|bytes?|chars?|tokens?|indices|index|items?|records?|blocks?|chunks?|epochs?|samples?|pixels?|pts?|between)[ \t:#(\[]*|` +
		`[A-Za-z0-9_/-]+\.[A-Za-z0-9]{1,8}:|` +
		`(?:^|[^A-Za-z])L[ \t]*[:#][ \t]*|` +
		`#[ \t]*|` +
		`(?:(?:^|[^\p{Han}])行(?:番号|数)?|範囲|ページ|第)[ \t:]*` +
		`)$`)

	postalRangeSuffixRE = regexp.MustCompile(`(?i)^[ \t]*(?:` +
		`(?:lines?|rows?|cols?|columns?|pages?|px|em|rem|vh|vw|pts?|ms|sec|secs|mins?|hz|khz|mhz|ghz|fps|dpi|rpm|bytes?|bits?|chars?|tokens?|items?|records?)\b|` +
		`%|℃|°[CF]\b|ページ|頁|万円|千円|億円|文字|` +
		`[行列](?:目|数|番号|から|まで|の|に|を|で|は|が|も|へ|と|、|。|,|\.|[ \t\r\n)\]}】」]|$)` +
		`)`)

	postalCueRE = regexp.MustCompile(
		jpPrefecture + `|` +
			`〒|郵便|郵送|住所|所在地|送付先|配送先|送り先|お届け先|宛先|丁目|番地|` +
			`(?i)(?:^|[^A-Za-z])(?:` +
			`postal|post[_ ]?code|postcode|zip[_ ]?code|zipcode|zip[ \t"']*[:=]|` +
			`japan|nippon|tokyo|osaka|kyoto|hokkaido|kanagawa|yokohama|saitama|chiba|aichi|nagoya|hyogo|kobe|fukuoka|sapporo|sendai|hiroshima|okinawa|` +
			`shibuya|shinjuku|minato|chiyoda|shinagawa|setagaya|meguro|toshima|taito|roppongi|ginza|akihabara|ikebukuro|umeda|namba|hakata|kawasaki|sakai|naha|` +
			`kanazawa|niigata|shizuoka|hamamatsu|okayama|kumamoto|kagoshima|nagasaki|nara|nagano|gifu|mie|shiga|ibaraki|tochigi|gunma|fukushima|miyagi|iwate|aomori|akita|yamagata|toyama|fukui|yamanashi|tottori|shimane|yamaguchi|tokushima|kagawa|ehime|kochi|saga|oita|miyazaki` +
			`)(?:$|[^A-Za-z])|` +
			`(?i)[a-z]{2,}-(?:ku|shi|ken|cho|machi|gun)\b`)

	postalAfterLocalityRE = regexp.MustCompile(
		`^[ \t\r\n,、]*(?:` +
			`(?:千代田|中央|港|新宿|文京|台東|墨田|江東|品川|目黒|大田|世田谷|渋谷|中野|杉並|豊島|北|荒川|板橋|練馬|足立|葛飾|江戸川)区|` +
			`[\p{Han}々ぁ-んァ-ヶー]{1,6}(?:町|村)|` +
			`(?P<city>[\p{Han}々ぁ-んァ-ヶー]{1,6}市)(?:$|[^場场価价長长民])` +
			`)`)

	nonCitySuffixes = map[string]bool{
		"城市": true, "都市": true, "超市": true, "上市": true, "退市": true,
		"股市": true, "楼市": true, "车市": true, "债市": true, "汇市": true,
		"期市": true, "牛市": true, "熊市": true, "开市": true, "闭市": true,
		"休市": true, "黑市": true, "闹市": true, "门市": true, "夜市": true,
		"集市": true, "菜市": true,
	}
)

// scanPostal detects unlabelled NNN-NNNN Japanese postal codes while rejecting
// code line ranges, North American phone tails, range dashes (en/em-dash), and
// bare numeric pairs lacking Japanese/postal context.
func scanPostal(in *scanInput, trimmed string, run int, add emit) {
	s := in.text
	if run < 4 || !strings.Contains(s, "-") {
		return
	}
	checkDash := len(in.raw) != len(s) && strings.ContainsAny(in.raw, "–—")
	cur := rawCursor{raw: in.raw}

	for _, match := range postalShapeRE.FindAllStringIndex(s, -1) {
		start, end := match[0], match[1]
		pre := prefix(s, start)
		if !bounded(s, start, end, nil) || otherDocRE.MatchString(pre) {
			continue
		}
		if postalPhonePrefix(pre) || postalRangeContext(s, pre, end) {
			continue
		}
		if trimmed != s[start:end] && !hasPostalContext(s, start, end) {
			continue
		}
		if checkDash {
			if r := cur.runeAt(start + 3); r == '–' || r == '—' {
				continue
			}
		}
		add(start, end, labelPostal)
	}
}

func postalPhonePrefix(pre string) bool {
	return postalPhonePrefixRE.MatchString(pre) || postalPhoneWordRE.MatchString(pre)
}

func postalRangeContext(s, pre string, end int) bool {
	if postalRangePrefixRE.MatchString(pre) {
		return true
	}
	tail := s[end:min(len(s), end+32)]
	return postalRangeSuffixRE.MatchString(tail)
}

func hasPostalContext(s string, start, end int) bool {
	before := postalBeforeWindow(s, start)
	after := postalAfterWindow(s, end)
	if postalCueRE.MatchString(before) || postalCueRE.MatchString(after) {
		return true
	}
	return hasTrailingMunicipality(after)
}

func hasTrailingMunicipality(after string) bool {
	m := postalAfterLocalityRE.FindStringSubmatchIndex(after)
	if m == nil {
		return false
	}
	cityStart, cityEnd := capture(postalAfterLocalityRE, m, "city")
	if cityStart >= 0 {
		city := after[cityStart:cityEnd]
		if len(city) >= 6 && nonCitySuffixes[city[len(city)-6:]] {
			return false
		}
	}
	return true
}

// postalBeforeWindow slices up to postalBeforeMax bytes before start, crossing
// at most one newline and stopping at blank lines or fenced code blocks.
func postalBeforeWindow(s string, start int) string {
	lo := max(0, start-postalBeforeMax)
	for lo < start && !utf8.RuneStart(s[lo]) {
		lo++
	}
	w := s[lo:start]
	if idx := strings.LastIndex(w, "```"); idx >= 0 {
		w = w[idx+3:]
	}
	if idx := strings.LastIndex(w, "\n\n"); idx >= 0 {
		w = w[idx+2:]
	}
	if idx := strings.LastIndex(w, "\r\n\r\n"); idx >= 0 {
		w = w[idx+4:]
	}
	if last := strings.LastIndexByte(w, '\n'); last >= 0 {
		if prev := strings.LastIndexByte(w[:last], '\n'); prev >= 0 {
			w = w[prev+1:]
		}
	}
	return w
}

// postalAfterWindow slices up to postalAfterMax bytes after end, crossing at
// most one newline and stopping at blank lines or fenced code blocks.
func postalAfterWindow(s string, end int) string {
	hi := min(len(s), end+postalAfterMax)
	for hi > end && hi < len(s) && !utf8.RuneStart(s[hi]) {
		hi--
	}
	w := s[end:hi]
	if idx := strings.Index(w, "```"); idx >= 0 {
		w = w[:idx]
	}
	if idx := strings.Index(w, "\n\n"); idx >= 0 {
		w = w[:idx]
	}
	if idx := strings.Index(w, "\r\n\r\n"); idx >= 0 {
		w = w[:idx]
	}
	if first := strings.IndexByte(w, '\n'); first >= 0 {
		if second := strings.IndexByte(w[first+1:], '\n'); second >= 0 {
			w = w[:first+1+second]
		}
	}
	return w
}
