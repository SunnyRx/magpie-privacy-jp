package detector

import (
	"regexp"
	"strings"
)

// Quotes, closing brackets and simple Markdown markers stay outside the span.
const (
	fieldClose  = `["'` + "`" + `*」】)\]]`
	fieldEnd    = `[ \t]*` + fieldClose + `{0,3}[ \t]*`
	assignment  = `(?::=|=>|[:=]|->|⇒|→)`
	valueOpen   = `[ \t]*["'` + "`" + `*「【]{0,3}[ \t]*`
	valueMarker = `[ \t]*` + assignment + `?` + valueOpen
	valueStart  = `(?:は|が|を|です)?` + valueMarker
	between     = fieldEnd + `(?:の?番号)?` + valueStart
	twelve      = `[0-9]{4}[ -]?[0-9]{4}[ -]?[0-9]{4}`
	residence   = `[A-Za-z]{2}[ -]?[0-9]{8}[ -]?[A-Za-z]{2}`
	// Underscores delimit keys in snake_case. A letter inside a word does not.
	englishLeft = `(?:^|[^A-Za-z])`
	licenseKey  = `(?:運転)?免許(?:証|情報記録)?(?:の?番号|No\.?)?|マイナ免許証|` + englishLeft + `driver_?licen[cs]e_?(?:no|number)`
	otpJapanese = `認証(?:用)?(?:コード|番号)|確認(?:用)?コード|ワンタイム(?:パスワード|コード|キー)|セキュリティコード|ログイン(?:認証)?コード|本人確認番号|認証用暗証番号|二段階認証(?:コード)?`
	otpEnglish  = `(?:SMS(?:認証)?コード|OTP)`
	otpWord     = `(?:` + otpJapanese + `|` + englishLeft + otpEnglish + `)`
	// The reverse form already requires a separator before the key.
	otpAfter = `(?:` + otpJapanese + `|` + otpEnglish + `(?:$|[^A-Za-z0-9_]))`
	otpValue = `(?:[0-9]{3}[ -][0-9]{3}|[0-9]{4,8})`
)

type fieldRule struct {
	label  string
	hints  hints
	re     *regexp.Regexp
	accept func(value, tail string) bool
}

func field(label, key, value string, accept func(string, string) bool) fieldRule {
	return fieldWithSeparator(label, key, between, value, accept)
}

func fieldWithSeparator(label, key, sep, value string, accept func(string, string) bool) fieldRule {
	re := regexp.MustCompile(`(?i)(?:` + key + `)` + sep + `(?P<value>` + value + `)`)
	return fieldRule{label, foldedHints(key), re, accept}
}

func withoutUnit(_, tail string) bool          { return !followedByUnit(tail) }
func nonRepetitiveDigits(value, _ string) bool { return !allSameDigit(stripSeparators(value)) }
func corporateNumber(value, _ string) bool     { return validCorporate(stripSeparators(value)) }

var fields = []fieldRule{
	fieldWithSeparator(labelLicense, licenseKey, between+`(?:第[ ]*)?`, twelve, nonRepetitiveDigits),
	field(labelMyNumber, `マイ[ ・]?ナンバー(?:カード)?|個人番号(?:カード)?|`+englishLeft+`my[_ ]?number`, twelve, nonRepetitiveDigits),
	field(labelResidence, `(?:特定)?在留カード(?:番号)?|特別永住者証明書(?:番号)?|`+englishLeft+`residence[_ ]?card(?:[_ ]?(?:no|number))?`, residence, nil),
	field(labelPension, `基礎年金(?:番号)?|年金手帳番号|基礎年金No\.?|`+englishLeft+`pension[_ ]?(?:no|number)`, `[0-9]{4}[ -]?[0-9]{6}`, nil),
	field(labelHealth, `(?:健康保険(?:証)?(?:の)?|被保険者(?:証)?(?:の)?|保険証(?:の)?)(?:記号[・/ -]?番号|記号と番号|記号番号)`, `[A-Za-z\p{Han}0-9]{1,12}(?:[ \t]*[-・/][ \t]*|[ \t]+(?:番号[ :=]*)?)[0-9]{1,10}(?:[-/][0-9]{2})?`, nil),
	// Only a 記号 field accepts a health identifier without a digit.
	field(labelHealth, `被保険者(?:証)?記号|健康保険(?:証)?記号|保険証記号`, `[A-Za-z0-9]{1,12}|[\p{Han}]{1,5}[A-Za-z0-9]{1,7}`, nil),
	field(labelHealth, `被保険者(?:証)?番号|健康保険(?:証)?番号|保険証番号|(?:健康保険証?|被保険者証?|保険証)[の ]*記号[ :=]*[A-Za-z\p{Han}0-9]{1,12}[ 、,]*番号`, `[0-9]{1,10}(?:[-/][0-9]{2})?`, nil),
	field(labelHealth, `(?:健康)?保険者番号`, `(?:[0-9]{8}|[0-9]{6})`, nil),
	field(labelHealth, `(?:被保険者証?|健康保険証?|保険証)(?:[の ]*記号[ :=]*[A-Za-z\p{Han}0-9]{1,12}[ 、,]*)?(?:番号[ :=]*[0-9]{1,10}[ 、,]*)?(?:の)?枝番`, `[0-9]{2}`, nil),
	field(labelBank, `(?:銀行|振込先|預金)?口座(?:番号|No\.?)|普通預金|当座預金|`+englishLeft+`bank[_ ]?account(?:[_ ]?(?:number|no))?`, `[0-9]{4,8}`, withoutUnit),
	field(labelBank, `(?:普通|当座)[ \t:]+`, `[0-9]{7}`, withoutUnit),
	field(labelBank, `(?:銀行|金融機関)(?:コード|番号)`, `[0-9]{4}`, withoutUnit),
	field(labelBank, `支店(?:番号|コード)|(?:^|[^\p{L}0-9_]|銀行|ゆうちょ)店(?:番号|番|コード)`, `[0-9]{3}`, withoutUnit),
	field(labelBank, `ゆうちょ(?:銀行)?(?:の)?[ \t]*(?:記号[・/ -]?番号|口座|記号)?|郵便振替(?:口座)?(?:番号)?|記号[・/]番号`, `(?:1[0-9]{3}0(?:[ -][0-9])?(?:[ -]|[ \t]*番号[ :=]*)[0-9]{0,7}1|0[0-9]{3}0[ -][0-9][ -][0-9]{1,6})`, withoutUnit),
	field(labelOTP, otpWord, otpValue, withoutUnit),
	{labelOTP, foldedHints(otpAfter), regexp.MustCompile(`(?i)(?P<value>` + otpValue + `)[ \t]*(?:が|は|を|:|です[。 ]?)[ \t]*(?:お客様の|今回の|ログイン用の)?` + otpAfter), withoutUnit},
	field(labelPostal, `〒|郵便番号|郵便コード|`+englishLeft+`(?:postal|zip|post)[_ ]?code|`+englishLeft+`postcode`, `[0-9]{3}[ -]?[0-9]{4}`, nil),
	field(labelCorporate, `法人番号|`+englishLeft+`corporate[_ ]?(?:no|number)`, `[0-9](?:[ -]?[0-9]{4}){3}|[0-9]{4}[ -][0-9]{2}[ -][0-9]{6}[ -]?[0-9]`, corporateNumber),
}

func (f fieldRule) scan(in *scanInput, add emit) {
	if !f.hints.matches(in) {
		return
	}
	s := in.text
	for _, match := range f.re.FindAllStringSubmatchIndex(s, -1) {
		start, end := capture(f.re, match, "value")
		f.addValue(s, start, end, add)
	}
}

func (f fieldRule) addValue(s string, start, end int, add emit) bool {
	// No field separator ends in '-'. Shape matches still allow 電話-090… via joinedByHyphen.
	if start > 0 && (asciiIdent(rune(s[start-1])) || s[start-1] == '-') {
		return false
	}
	if !rightEdge(s, end) || f.accept != nil && !f.accept(s[start:end], s[end:]) {
		return false
	}
	add(start, end, f.label)
	return true
}

type shapeRule struct {
	label   string
	re      *regexp.Regexp
	minRun  int
	hint    string
	allowID *regexp.Regexp
	accept  func(s string, start, end int, trimmed string) bool
}

var shapes = []shapeRule{
	{label: labelMyNumber, re: regexp.MustCompile(twelve), minRun: 4, accept: unlabelledMyNumber},
	{
		label: labelInvoice, minRun: 4, hint: "t",
		re: regexp.MustCompile(`[Tt][ -]?[0-9](?:[ -]?[0-9]{4}){3}|[Tt][ -]?[0-9]{3}[ -][0-9]{4}[ -][0-9]{6}`),
		// These ID headings are meaningful only for a T + 13 digit value.
		allowID: regexp.MustCompile(`(?i)` + invoiceHeading + idEnd),
	},
	{label: labelResidence, re: regexp.MustCompile(`[A-Z]{2}[0-9]{8}[A-Z]{2}`), minRun: 8},
}

var (
	uuidPrefixRE     = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-$`)
	prevBareNumRE    = regexp.MustCompile(`(?:^|[\s,\[({|])-?[0-9]{1,8}(?:\.[0-9]+)?[,;]?[ \t]+$`)
	nextBareNumRE    = regexp.MustCompile(`^(?:[,;]?[ \t]+|[ \t]*[,;][ \t]*)-?[0-9]{1,8}(?:\.[0-9]+)?(?:$|[\s,;\]})|])`)
	meshLinePrefixRE = regexp.MustCompile(`(?:^|\n)[ \t]*(?:f|v|vt|vn|vp|l|p|(?i:tri|face|quad|idx|indices))[ \t]+$`)
)

// A labelled My Number can contain a transcription error (except all-same
// placeholder digits). Otherwise require a valid check digit, consistent
// separators, and reject numeric tables/3D mesh index sequences.
func unlabelledMyNumber(s string, start, end int, trimmed string) bool {
	value := s[start:end]
	if len(value) == 14 {
		if value[4] != value[9] {
			return false
		}
	} else if trimmed != value {
		return false
	}
	if !validMyNumber(stripSeparators(value)) || uuidPrefixRE.MatchString(prefix(s, start)) {
		return false
	}
	if len(value) == 14 && value[4] == ' ' {
		return !meshOrSequenceMyNumber(s, start, end, value)
	}
	return true
}

func meshOrSequenceMyNumber(s string, start, end int, value string) bool {
	pre := prefix(s, start)
	if prevBareNumRE.MatchString(pre) || meshLinePrefixRE.MatchString(pre) {
		return true
	}
	if nextBareNumRE.MatchString(s[end:min(len(s), end+32)]) {
		return true
	}
	// Mesh vertex/face index triples never emit leading zeros and cluster tightly
	// across any triangle/quad winding order.
	if value[0] != '0' && value[5] != '0' && value[10] != '0' {
		a, b, c := parseFourDigits(value[0:4]), parseFourDigits(value[5:9]), parseFourDigits(value[10:14])
		if a > b {
			a, b = b, a
		}
		if b > c {
			b, c = c, b
		}
		if a > b {
			a, b = b, a
		}
		if ((b == a+1 || c == b+1) && c-a <= 2000) || c-a <= 300 {
			return true
		}
	}
	return false
}

func parseFourDigits(s string) int {
	return int(s[0]-'0')*1000 + int(s[1]-'0')*100 + int(s[2]-'0')*10 + int(s[3]-'0')
}

func (r shapeRule) scan(s, lower, trimmed string, run int, add emit) {
	if run < r.minRun || !strings.Contains(lower, r.hint) {
		return
	}
	for _, match := range r.re.FindAllStringIndex(s, -1) {
		start, end := match[0], match[1]
		if !bounded(s, start, end, r.allowID) || otherDocRE.MatchString(prefix(s, start)) {
			continue
		}
		if r.accept == nil || r.accept(s, start, end, trimmed) {
			add(start, end, r.label)
		}
	}
}

func scanNumbers(in *scanInput, run int, add emit) {
	s := in.text
	// Insurance symbols and branch numbers can have fewer than three digits.
	if run < 3 && !strings.Contains(s, "保険") {
		return
	}
	for _, f := range fields {
		f.scan(in, add)
	}
	trimmed := strings.TrimSpace(s)
	for _, r := range shapes {
		r.scan(s, in.lowercase(), trimmed, run, add)
	}
	scanPostal(in, trimmed, run, add)
	scanPhones(s, run, add)
}

const (
	idSuffix       = `(?:[. _-]?(?:id|no\.?|num(?:ber)?|code))?`
	jpIDSuffix     = `(?:番号?|コード|ID|No\.?)`
	idEnd          = `["' \t:#=._()\[\]【】「」>→⇒-]{0,12}$`
	invoiceHeading = `(?:` + englishLeft + `invoice` + idSuffix + `|請求` + jpIDSuffix + `?(?:は|が)?)`
	englishID      = englishLeft + `(?:order|trace|req(?:uest)?|session|record|build|item|product|account|user|job|customer|transaction|track(?:ing)?|message|event|commit|revision|model|issue|bug|serial|ticket|reference|version|sku|hash|price|amount|cost|id)` + idSuffix
	// 型 and 品 also end ordinary words. 問合せ alone can introduce a phone.
	jpID = `(?:(?:注文|発注|社員|会員|顧客|受付|予約|管理|照会|整理|伝票|追跡|伝送|製造|商品|取引|配送|荷物|ロット|バージョン|版数|製品|請求額|金額|価格|订单|编号|訂單|流水)` + jpIDSuffix + `?|型式|(?:型|品|` + inquiryWord + `[ \t]*の?)` + jpIDSuffix + `)(?:は|が)?`
)

var (
	idContextRE  = regexp.MustCompile(`(?i)(?:` + englishID + `|` + jpID + `|` + invoiceHeading + `)` + idEnd)
	otherDocRE   = regexp.MustCompile(`(?:免許(?:証|情報記録)?|法人|基礎年金|保険証|口座)(?:番号)?[ \t"':=第)\]【】「」]{0,12}$`)
	unitsRE      = regexp.MustCompile(`(?i)^[ \t]?(?:円|件|ポイント|バイト|年(?:度|版)?|bytes?\b|[kmgt]i?b\b|ms\b|秒|行目|個|人分|件目)`)
	onlyDigitsRE = regexp.MustCompile(`^[0-9]+$`)
)

func prefix(s string, i int) string { return s[max(0, i-112):i] }

func joinedByHyphen(s string, start int) bool {
	return start >= 2 && s[start-1] == '-' && (asciiIdent(rune(s[start-2])) || s[start-2] == '-')
}

func rightEdge(s string, end int) bool {
	return (end == len(s) || !asciiIdent(rune(s[end]))) && !(end+1 < len(s) && s[end] == '-' && asciiIdent(rune(s[end+1])))
}

// A counter and the first character of the next field can look alike.
// Keep a bounded window and exclude common Japanese field headings first.
func followedByUnit(s string) bool {
	tail := strings.TrimLeft(s[:min(len(s), 64)], " \t")
	for _, field := range []string{"個人", "年齢", "年金", "年月日", "件名", "人分け"} {
		if strings.HasPrefix(tail, field) {
			return false
		}
	}
	return unitsRE.MatchString(tail)
}

func bounded(s string, start, end int, allowID *regexp.Regexp) bool {
	if !rightEdge(s, end) || end < len(s) && s[end] == '/' || followedByUnit(s[end:]) {
		return false
	}
	pre := prefix(s, start)
	if start > 0 && asciiIdent(rune(s[start-1])) {
		// In TEL(03)... and TEL+81... the delimiter belongs to the span.
		return (s[start] == '(' || s[start] == '+') && allowedHeading(pre, allowID)
	}
	if start > 0 && (s[start-1] == '/' || s[start-1] == '+' || s[start-1] == '$') {
		return false
	}
	return !joinedByHyphen(s, start) && !idContextRE.MatchString(pre) || allowedHeading(pre, allowID)
}

func allowedHeading(pre string, allowID *regexp.Regexp) bool {
	if allowID == nil {
		return false
	}
	match := allowID.FindStringIndex(pre)
	if match == nil {
		return false
	}
	// A suffix such as _invoice must not override an earlier order or trace ID.
	return !strings.HasPrefix(pre[match[0]:], "_") || !idContextRE.MatchString(pre[:match[0]])
}

var separators = strings.NewReplacer("-", "", " ", "", "(", "", ")", "")

func stripSeparators(v string) string { return separators.Replace(v) }

func allSameDigit(d string) bool {
	if d == "" {
		return false
	}
	for i := 1; i < len(d); i++ {
		if d[i] != d[0] {
			return false
		}
	}
	return true
}

// J-LIS: the eleven digits are weighted from the right, cycling 2 through 7.
// A correct digit does not prove that a number was ever issued.
func validMyNumber(d string) bool {
	if len(d) != 12 || !onlyDigitsRE.MatchString(d) || allSameDigit(d) {
		return false
	}
	sum := 0
	for i := 0; i < 11; i++ {
		sum += int(d[10-i]-'0') * (i%6 + 2)
	}
	rem := sum % 11
	return int(d[11]-'0') == mapRemainder(rem)
}
func mapRemainder(r int) int {
	if r < 2 {
		return 0
	}
	return 11 - r
}

// The NTA corporate identifier has a leading check digit. This does not
// apply to all invoice registration numbers (notably sole proprietors).
func validCorporate(d string) bool {
	if len(d) != 13 || !onlyDigitsRE.MatchString(d) {
		return false
	}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(d[12-i]-'0') * (1 + i%2)
	}
	return int(d[0]-'0') == 9-sum%9
}
