package detector

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// These fixtures are synthetic, including deliberately invalid document
// numbers. No example has been looked up against an external registry.
func TestOneValue(t *testing.T) {
	cases := [][3]string{
		{"JP_PHONE", "090-1234-5678", "連絡は090-1234-5678まで。"},
		{"JP_PHONE", "＋８１　９０　１２３４　５６７８", "携帯：＋８１　９０　１２３４　５６７８。"},
		{"JP_PHONE", "+81 (0)90-1234-5678", "Tel: +81 (0)90-1234-5678"},
		{"JP_PHONE", "(090)1234-5678", "(090)1234-5678"},
		{"JP_PHONE", "03(5555)1212", "03(5555)1212"},
		{"JP_PHONE", "+81355551212", "+81355551212"},
		{"JP_PHONE", "+81-6-6555-1234", "+81-6-6555-1234"},
		{"JP_PHONE", "０３ー５５５５－１２１２", "電話：０３ー５５５５－１２１２"},
		{"JP_PHONE", "060-1234-5678", "060-1234-5678"},
		{"JP_PHONE", "07012345678", "07012345678"},
		{"JP_PHONE", "050-1234-5678", "IP電話 050-1234-5678"},
		{"JP_PHONE", "080-1234-0001", "080-1234-0001"},
		{"JP_PHONE", "011-123-4567", "011-123-4567"},
		{"JP_PHONE", "0467-12-3456", "0467-12-3456"},
		{"JP_PHONE", "04992-1-2345", "04992-1-2345"},
		{"JP_PHONE", "0355551212", `{"電話番号":"0355551212"}`},
		{"JP_PHONE", "0120-123-456", "0120-123-456"},
		{"JP_PHONE", "0800-123-4567", "0800-123-4567"},
		{"JP_POSTAL", "１２３－４５６７", "住所：〒１２３－４５６７"},
		{"JP_POSTAL", "1234567", "郵便番号は1234567"},
		{"JP_POSTAL", "123-4567", "123-4567"},
		{"JP_MY_NUMBER", "1234 5678 9018", "書類 1234 5678 9018。"},
		{"JP_MY_NUMBER", "123456789018", "123456789018"},
		{"JP_MY_NUMBER", "１２３４－５６７８－９０１９", "個人番号：１２３４－５６７８－９０１９"},
		{"JP_MY_NUMBER", "123456789019", `{"マイナンバー":"123456789019"}`},
		{"JP_CORPORATE", "2123400005678", "法人番号：2123400005678"},
		{"JP_INVOICE", "Ｔ－１２３４５６７８９０１２３", "登録番号：Ｔ－１２３４５６７８９０１２３"},
		{"JP_RESIDENCE", "AB12345678CD", "在留カード番号：AB12345678CD"},
		{"JP_RESIDENCE", "ＺＺ００００００００ＡＢ", "ＺＺ００００００００ＡＢ"},
		{"JP_LICENSE", "1234-5678-9018", "運転免許証番号：第1234-5678-9018号"},
		{"JP_PENSION", "1234-567890", "基礎年金番号 1234-567890"},
		{"JP_HEALTH", "12345678-9876-01", "被保険者記号・番号：12345678-9876-01"},
		{"JP_HEALTH", "123456", "保険者番号：123456"},
		{"JP_HEALTH", "1234", "被保険者番号：1234"},
		{"JP_HEALTH", "北東１２３", "保険証記号：北東１２３"},
		{"JP_BANK", "1234567", "口座番号：1234567"},
		{"JP_BANK", "1234567", "普通 1234567"},
		{"JP_BANK", "123", "支店番号：123"},
		{"JP_BANK", "1234", "金融機関コード 1234"},
		{"JP_BANK", "空想銀行", "銀行名：空想銀行"},
		{"JP_BANK", "架空支店", "支店名：架空支店"},
		{"JP_BANK", "12340-12345671", "ゆうちょ銀行 記号番号：12340-12345671"},
		{"JP_BANK", "01230-4-123456", "郵便振替口座番号：01230-4-123456"},
		{"JP_OTP", "654321", "認証コードは654321です。"},
		{"JP_OTP", "１２３　４５６", "ワンタイムパスワード：１２３　４５６。"},
		{"JP_OTP", "123456", "123456が確認コードです。"},
		{"JP_OTP", "123456", `{"認証コード": "123456"}`},
		{"JP_ADDRESS", "東京都架空区見本町１丁目２番３号", "住所：東京都架空区見本町１丁目２番３号。"},
		{"JP_NAME", "見本　太郎", "氏名：見本　太郎"},
		{"JP_PLATE", "品川 330 さ 12-34", "車両番号：品川 330 さ 12-34"},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%s_%02d", tc[0], i), func(t *testing.T) {
			hits := Scan(tc[2])
			if len(hits) != 1 || hits[0].Label != tc[0] || tc[2][hits[0].Start:hits[0].End] != tc[1] {
				t.Errorf("%q -> %v, want %q %q", tc[2], hits, tc[0], tc[1])
			}
		})
	}
}

func TestShouldPassThrough(t *testing.T) {
	for i, s := range []string{
		"", "〒", "マイナンバーを入力してください", "口座番号の確認", "(090)", "000000000000", "1234-5678-9019", "個人番号 1234567890123", "製造番号: 1234-5678-9018", "注文番号：09012345678", "order_id=090-1234-5678", `{"order_id":"09012345678"}`, "顧客ID: 123-4567", "商品コード：AB12345678CD", "serial=AB12345678CD", "trace_id=T1234567890123", "税込 09012345678円", "09012345678 bytes", "1234567", "123456", "1234567890", "0355551212", "090-1234-567", "090-1234-56789", "123-4567-8901", "12345678-1234", "12345678901234567890", "+1-800-123-4567", "+86 139 0000 0000", "v1.2.3", "2026-12-25", "bin/09012345678/log", "build_09012345678", "v123-4567", "ID: 123-4567", "東京都へ旅行する", "名前を入力", "キャラクター名：架空太郎", "主人公の名前：架空太郎", "バージョンは 123-4567 です。", "注文番号は09012345678", "製品番号：AB01234567ZZ", "法人番号 1123400005678", "T12345678901234", "認証コード 1234円", "認証コードは3分以内に入力してください", "進捗は123456件", "保険者番号の入力", "[JP_PHONE] [JP_ADDRESS]", "https://example.invalid/123-4567/", "abc_１２３４－５６７８－９０１８", "name@example.invalid", "株式会社見本商店", "1234-567890", "020-1234-5678", "ゲームの登場人物は東京に住んでいる。",
	} {
		t.Run(fmt.Sprintf("case_%02d", i), func(t *testing.T) {
			if h := Scan(s); len(h) != 0 {
				t.Errorf("unexpected hit on %q: %+v", s, h)
			}
		})
	}
}

func TestOriginalByteOffsets(t *testing.T) {
	raw := "𠮷野　カフェー / 電話：０９０－１２３４‐５６７８、〒１２３ー４５６７、認証コードは７６５４３２です。"
	want := []string{"０９０－１２３４‐５６７８", "１２３ー４５６７", "７６５４３２"}
	hits := Scan(raw)
	if len(hits) != len(want) {
		t.Fatalf("unexpected count %v", hits)
	}
	for i, h := range hits {
		if raw[h.Start:h.End] != want[i] {
			t.Errorf("offset %d: %q", i, raw[h.Start:h.End])
		}
	}
	if normalize("カード/タワー/３ー４") != "カード/タワー/3-4" {
		t.Fatal("long vowel marks were damaged")
	}
}
func TestAdjacentFields(t *testing.T) {
	for _, tc := range [][2]string{
		{"被保険者記号：1234567 番号：654321 枝番：01", "被保険者記号：[JP_HEALTH] 番号：[JP_HEALTH] 枝番：[JP_HEALTH]"},
		{"保険証記号：1234567 番号：654321 枝番：01", "保険証記号：[JP_HEALTH] 番号：[JP_HEALTH] 枝番：[JP_HEALTH]"},
		{"運転免許証番号：1234-5678-9018 個人番号：1234-5678-9018", "運転免許証番号：[JP_LICENSE] 個人番号：[JP_MY_NUMBER]"},
		{"氏名：架空 太郎　フリガナ：カクウ タロウ　〒１２３－４５６７", "氏名：[JP_NAME]　フリガナ：[JP_NAME]　〒[JP_POSTAL]"},
		{"住所：東京都架空区青葉町１－２－３　架空ハイツ２０１号室　電話：＋８１（０）９０－１２３４－５６７８", "住所：[JP_ADDRESS]　電話：[JP_PHONE]"},
		{"口座番号：1234567 / 支店番号：123 / 銀行名：見本銀行", "口座番号：[JP_BANK] / 支店番号：[JP_BANK] / 銀行名：[JP_BANK]"},
		{"+81-120-123-456", "[JP_PHONE]"},
		{"price=123-4567 普通 2026年 普通 1000円 普通 1234567円", "price=123-4567 普通 2026年 普通 1000円 普通 1234567円"},
		{"被保険者記号：未記入。2026年", "被保険者記号：未記入。2026年"},
		{"銀行口座と年金については書類で確認する。", "銀行口座と年金については書類で確認する。"},
		{"氏名：風見 葉月\n認証コード：123456\n注文番号：09012345678", "氏名：[JP_NAME]\n認証コード：[JP_OTP]\n注文番号：09012345678"},
		{"支店番号：１２３", "支店番号：[JP_BANK]"},
		{"口座番号：1234567　個人番号：123456789019", "口座番号：[JP_BANK]　個人番号：[JP_MY_NUMBER]"},
		{"認証コード：123456 個人番号：123456789019", "認証コード：[JP_OTP] 個人番号：[JP_MY_NUMBER]"},
		{"口座番号：1234567 年齢：25", "口座番号：[JP_BANK] 年齢：25"},
		{`認証コード := "654321"`, `認証コード := "[JP_OTP]"`},
		{`{"販売店コード":"123"}`, `{"販売店コード":"123"}`},
		{"店舗番号：123　販売店番号：123　店番：321", "店舗番号：123　販売店番号：123　店番：[JP_BANK]"},
		{"郵便番号：〒１２３－４５６７　件名：申請", "郵便番号：〒[JP_POSTAL]　件名：申請"},
		{"品川 30A さ ・123", "[JP_PLATE]"},
	} {
		var result strings.Builder
		last := 0
		for _, h := range Scan(tc[0]) {
			result.WriteString(tc[0][last:h.Start])
			result.WriteString("[" + h.Label + "]")
			last = h.End
		}
		result.WriteString(tc[0][last:])
		if result.String() != tc[1] {
			t.Errorf("got %q want %q", result.String(), tc[1])
		}
	}
}

func TestCheckDigits(t *testing.T) {
	for _, n := range []string{"000000000060", "987654321000", "123456789018", "000000000019"} {
		if !validMyNumber(n) {
			t.Errorf("valid vector %s rejected", n)
		}
	}
	for _, n := range []string{"000000000000", "111111111111", "999999999999", "123456789019", "1234", "ABC456789018"} {
		if validMyNumber(n) {
			t.Errorf("invalid vector %s accepted", n)
		}
	}
	if !validCorporate("2123400005678") || validCorporate("3123400005678") {
		t.Fatal("corporate check digit")
	}
}
func TestManifest(t *testing.T) {
	b, err := os.ReadFile("../../package.json")
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Name   string
		Magpie struct {
			PrivacyRules struct {
				Command    string
				Categories []struct {
					ID, Label     string
					On            bool
					Name, Summary map[string]string
				}
			}
		}
	}
	if err = json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	pack := p.Magpie.PrivacyRules
	if p.Name != "magpie-privacy-jp" || pack.Command != "bin/detect" {
		t.Fatal("unexpected package")
	}
	label := regexp.MustCompile(`^JP_[A-Z0-9_]{1,21}$`)
	id := regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	seen := map[string]bool{}
	for _, c := range pack.Categories {
		if !label.MatchString(c.Label) || !id.MatchString(c.ID) || seen[c.ID] || seen[c.Label] || c.On {
			t.Errorf("category %s", c.Label)
		}
		seen[c.ID] = true
		seen[c.Label] = true
		for _, l := range []string{"ja", "zh", "en"} {
			if c.Name[l] == "" || c.Summary[l] == "" {
				t.Errorf("missing %s %s", l, c.Label)
			}
		}
	}
	for _, k := range strings.Fields("MY_NUMBER PHONE POSTAL ADDRESS NAME BANK OTP RESIDENCE LICENSE PENSION HEALTH PLATE CORPORATE INVOICE") {
		if !seen["JP_"+k] {
			t.Errorf("missing %s", k)
		}
	}
}
func FuzzRanges(f *testing.F) {
	for _, s := range []string{"氏名：見本 太郎", "電話：０９０ー１２３４ー５６７８", "番号：\x00👤〒123-4567", "\xff\xfe０-１", "〒100-0001 東京都架空区見本町１－２－３"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 65536 {
			return
		}
		last := 0
		for _, h := range Scan(s) {
			if h.Start < last || h.End <= h.Start || h.End > len(s) || h.Score < 0 || h.Score > 1 {
				t.Fatal("range")
			}
			if utf8.ValidString(s) && !utf8.ValidString(s[h.Start:h.End]) {
				t.Fatal("split rune")
			}
			last = h.End
		}
	})
}
func BenchmarkScan(b *testing.B) {
	for name, input := range map[string]string{"source": strings.Repeat("if x != 0 { return 42 } // ordinary text\n", 300), "form": strings.Repeat("氏名：見本　太郎　携帯：０９０－１２３４－５６７８　認証コード：１２３４５６。\n", 100), "prose": strings.Repeat("今日は昨日よりも少し早めに家を出て、駅の近くで待ち合わせた。\n", 120)} {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(input)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				Scan(input)
			}
		})
	}
}
