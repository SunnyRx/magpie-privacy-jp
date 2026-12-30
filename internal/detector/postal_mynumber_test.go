package detector

import (
	"strings"
	"testing"
)

func TestPostalFalsePositiveRegression(t *testing.T) {
	// Real production false positives: code line ranges, en/em dashes, CJK code
	// comments, North American phone tails, and bare numeric intervals.
	for _, raw := range []string{
		`PrototypeBootstrap.cs, lines 900-1029` + "\n900: }\n901:\n902: // 恢复后保存窗口",
		"PrototypeBootstrap.cs:420-1240",
		"src/app.go:930-1135",
		"lines 990-1125",
		"rows 920-1230",
		"pages 841-1240",
		"L994-1005",
		"L: 994-1005",
		"#994-1005",
		"960–1439",
		"960—1439",
		"東京都渋谷区 960–1439",
		"東京都渋谷区 960—1439",
		"900-1029行目を確認",
		"900-1029行の修正",
		"900-1029 lines",
		"900-1029 px",
		"900-1029%",
		"900-1029℃",
		"ここ全部都需要恢复 900-1029",
		"不知道为什么 900-1029",
		"缓冲区 900-1029 区间",
		"PrototypeBootstrap.cs の 900-1029 を確認してください。復元後にウィンドウを保存する",
		"memory address 900-1029",
		"foo.zip (900-1029)",
		"Francisco, CA 94105  (866) 320-7219  You should note",
		"Tokyo office call (866) 320-7219",
		"Tokyo +1 866 320-7219",
		"Tokyo +1-866 320-7219",
		"Tokyo 866 320-7219",
		"Tokyo 866.320-7219",
		"Tokyo Tel: 320-7219",
		"Tokyo ext. 320-7219",
		"Tokyo\n\nlines 900-1029",
		"Tokyo\n```\n900-1029\n```",
		"900-1029 城市发展",
		"900-1029 市場調査",
		"900-1029 市民ホール",
	} {
		checkUnmatched(t, raw)
	}
}

func TestPostalRecallBoundaries(t *testing.T) {
	// Standalone postal codes and labelled codes (including en-dash when explicitly labelled).
	checkValue(t, "JP_POSTAL", "", "123-4567", "")
	checkValue(t, "JP_POSTAL", "〒", "150–0001", "")
	checkValue(t, "JP_POSTAL", "postcode: ", "150-0001", "")
	checkValue(t, "JP_POSTAL", "post_code=", "150-0001", "")
	checkValue(t, "JP_POSTAL", `{"zip": "`, "150-0001", `"}`)

	// Full-width colon after 住所 normalizes to ':' right before postal code.
	checkValue(t, "JP_POSTAL", "住所：", "150-0001", " 東京都")
	checkValue(t, "JP_POSTAL", "送付先：", "150-0001", "")

	// Municipalities that start with characters overlapping range units (行, 名, 台) or omit prefecture.
	checkValue(t, "JP_POSTAL", "", "361-0001", " 行田市")
	checkValue(t, "JP_POSTAL", "", "824-0001", " 行橋市")
	checkValue(t, "JP_POSTAL", "", "460-0001", " 名古屋市")
	checkValue(t, "JP_POSTAL", "", "110-0001", " 台東区")
	checkValue(t, "JP_POSTAL", "", "150-0001", " 渋谷区")
	checkValue(t, "JP_POSTAL", "", "501-5627", " 白川村")
	checkValue(t, "JP_POSTAL", "", "150-0001", "\n渋谷区")

	// English/Romaji Japanese address context.
	checkValue(t, "JP_POSTAL", "Hotel ", "150-0001", " Tokyo")
	checkValue(t, "JP_POSTAL", "Shibuya-ku ", "150-0001", ", Japan")
	checkValue(t, "JP_POSTAL", "Mail ", "100-0001", " Tokyo")
	checkValue(t, "JP_POSTAL", "Sent from ", "150-0001", ", Tokyo, Japan")

	// Contact/bank labels ending in 先 or 行 must not falsely block postal codes.
	checkValue(t, "JP_POSTAL", "みずほ銀行 ", "150-0001", " 東京都渋谷区")
	checkValue(t, "JP_POSTAL", "空想銀行：", "150-0001", " 東京都")
	checkValue(t, "JP_POSTAL", "連絡先：", "150-0001", " 東京都渋谷区")
	checkValue(t, "JP_POSTAL", "お問い合わせ先：", "100-0001", " 東京都千代田区")
	// rawCursor skips en-dash range and still matches a subsequent ASCII-hyphen postal code.
	checkValue(t, "JP_POSTAL", "東京都渋谷区 960–1439 / ", "150-0001", "")

	// List bullets and preceding Japanese toll-free phone numbers must not block postal codes.
	checkValue(t, "JP_POSTAL", "(1) ", "150-0001", " 東京都")

	raw := "0120-123-456 150-0001 東京都"
	hits := Scan(raw)
	if len(hits) != 2 || hits[0].Label != "JP_PHONE" || hits[1].Label != "JP_POSTAL" || raw[hits[1].Start:hits[1].End] != "150-0001" {
		t.Fatalf("%q -> %+v", raw, hits)
	}
}

func TestMyNumberFalsePositiveRegression(t *testing.T) {
	for _, raw := range []string{
		// All-same placeholder digits in both labelled and unlabelled modes.
		"個人番号：000000000000",
		"マイナンバー：0000-0000-0000",
		"マイナンバー：9999-9999-9999",
		"運転免許証番号：000000000000",
		"運転免許証番号：1111-1111-1111",
		"00000000-0000-0000-0000-000000000000",
		"00000000-0000-0000-0000-123456789018",

		// Mixed separators and trailing hyphenated alphanumeric serials.
		"1234-5678 9018",
		"1234 5678-9018",
		"1234-5678-9018-ABCD",

		// Real production 3D mesh vertex/face index triples (all winding orders) & numeric streams.
		"3986 4271 4272",
		"3986 4272 4271",
		"4272 4271 3986",
		"3889 3920 3921",
		"4117 4118 4150",
		"4150 4118 4117",
		"2225 2256 2257",
		"2288 2289 2320",
		"f 1234 5678 9018",
		"v 1234 5678 9018",
		"3 1234 5678 9018",
		"9999 1234 5678 9018",
		"1234 5678 9018 9999",
		"[100, 1234 5678 9018]",
	} {
		checkUnmatched(t, raw)
	}
}

func TestMyNumberRecallBoundaries(t *testing.T) {
	// Labelled transcription errors still match as long as digits are not all identical.
	checkValue(t, "JP_MY_NUMBER", "個人番号：", "123456789012", "")
	checkValue(t, "JP_MY_NUMBER", "マイナンバー：", "1234-5678-9019", "")

	// Legitimate unlabelled space-separated My Numbers next to dates, ordinals, and phones.
	checkValue(t, "JP_MY_NUMBER", "2026-12-30 ", "1234 5678 9018", "")
	checkValue(t, "JP_MY_NUMBER", "No.1 ", "1234 5678 9018", "")
	checkValue(t, "JP_MY_NUMBER", "", "1234 5678 9018", " 2026年")
	checkValue(t, "JP_MY_NUMBER", "", "1234-5678-9018", "")
	// Leading-zero space-grouped My Number is never a mesh index.
	checkValue(t, "JP_MY_NUMBER", "書類 ", "0000 0000 0060", "。")

	raw := "9876 5432 1000 090-1234-5678"
	hits := Scan(raw)
	if len(hits) != 2 || hits[0].Label != "JP_MY_NUMBER" || hits[1].Label != "JP_PHONE" {
		t.Fatalf("%q -> %+v", raw, hits)
	}

	// Ensure postalWindow stays UTF-8 safe even when slicing near multi-byte runes.
	pad := strings.Repeat("あ", 40)
	sample := pad + "東京都 " + "150-0001" + " " + pad
	hits = Scan(sample)
	if len(hits) != 1 || hits[0].Label != "JP_POSTAL" || sample[hits[0].Start:hits[0].End] != "150-0001" {
		t.Fatalf("utf8 window -> %+v", hits)
	}
}
