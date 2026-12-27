package detector

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Mark only the intended bytes. These are synthetic values, already folded
// to ASCII digits, separators and spaces by the caller.
var jpTestMark = regexp.MustCompile(`\[\[(JP_ADDRESS|JP_NAME|JP_PLATE)\|([^\]]+)\]\]`)

func jpCheckMarks(t *testing.T, marked string) {
	t.Helper()
	type span struct {
		start, end int
		label      string
	}
	var b strings.Builder
	pos := 0
	want := map[span]bool{}
	for _, m := range jpTestMark.FindAllStringSubmatchIndex(marked, -1) {
		b.WriteString(marked[pos:m[0]])
		start := b.Len()
		b.WriteString(marked[m[4]:m[5]])
		want[span{start, b.Len(), marked[m[2]:m[3]]}] = true
		pos = m[1]
	}
	b.WriteString(marked[pos:])
	s := b.String()
	scanText(s, func(i, j int, label string) {
		if i < 0 || j <= i || j > len(s) || !utf8.ValidString(s[i:j]) {
			t.Fatalf("invalid byte range %s [%d,%d) in %q", label, i, j, s)
		}
		hit := span{i, j, label}
		if !want[hit] {
			t.Errorf("unexpected %s [%d,%d) %q in %q", label, i, j, s[i:j], s)
		}
		delete(want, hit)
	})
	for hit := range want {
		t.Errorf("missing %s [%d,%d) %q in %q", hit.label, hit.start, hit.end, s[hit.start:hit.end], s)
	}
}

func TestScanTextAddresses(t *testing.T) {
	for _, s := range []string{
		"発送は[[JP_ADDRESS|東京都星雲区青空町2-8-19]]へ。",
		"[[JP_ADDRESS|東京都青空区星見町1-2-3]] [[JP_PLATE|品川 300 あ 12-34]] 氏名: [[JP_NAME|月野美雨]] 性別: 女",
		"氏名: [[JP_NAME|星野朝葉]] 所属: 空色部 / 住所: [[JP_ADDRESS|青葉区月見台1-2-3]] 料金 300円",
		"〒000-0000 [[JP_ADDRESS|大阪府雲野市北区青空1丁目2番3号 北風マンション502号室]]、電話: 000-0000-0000",
		"旧居「[[JP_ADDRESS|神奈川県 星雲市 西区 みなとみらい 6-7-8 サンライズ雲野 302]]」にて",
		"[[JP_ADDRESS|北海道雪花市中央区北1条西2丁目3-4 雪花ハイツ301]]です。",
		"[[JP_ADDRESS|京都府空野郡風見町大字星原123番地の4]]。",
		"[[JP_ADDRESS|福岡県花町市星ヶ丘3丁目1-4 ABCビル5F]]で会いましょう",
		"[[JP_ADDRESS|東京都空色区梅町一丁目2番3号]]電話番号: 000-000-0000",
		"【住所】[[JP_ADDRESS|星空市青葉町10-11-12 メゾン月 201号室]] 氏名: [[JP_NAME|風見 葉月]]",
		"送付先: [[JP_ADDRESS|花雲区月ノ丘1-23 桜ビル]]、",
		"配送先は[[JP_ADDRESS|空野町88番地]] 000-0000-0000",
		"現住所 = [[JP_ADDRESS|東京都風見区青空町1-2-3]]氏名:[[JP_NAME|星野 朝葉]] 電話:000-0000-0000",
		`{"住所":"[[JP_ADDRESS|新潟県白雪市大空町4-5-6]]","氏名":"[[JP_NAME|花野美雨]]"}`,
		"住所: [[JP_ADDRESS|星空市小雪町2-4-5]]\n[[JP_ADDRESS|埼玉県若葉市空色町1-2-3]] 000-0000-0000",
		"[[JP_ADDRESS|東京都若葉区星空町1-2-3]]と[[JP_ADDRESS|東京都若葉区星空町1-2-3]]。",
	} {
		jpCheckMarks(t, s)
	}
}

func TestScanTextNameFields(t *testing.T) {
	for _, s := range []string{
		"氏名: [[JP_NAME|月野 美雨]] 様\nフリガナ: [[JP_NAME|ツキノ ミウ]]",
		"お名前=[[JP_NAME|花見あおい]]、ふりがな=[[JP_NAME|はなみ あおい]]。",
		"【氏名】[[JP_NAME|佐々木 花音]]様 (連絡先)",
		"氏名(フリガナ): [[JP_NAME|ホシノアサハ]] / 氏名カナ: [[JP_NAME|ﾎｼﾉ ｱｻﾊ]]",
		"ご氏名\t[[JP_NAME|髙森 葉]] 住所: [[JP_ADDRESS|雲野市桜町1-2-3]]",
		"名前: [[JP_NAME|空野小雪]] フリガナ: [[JP_NAME|ソラノ コユキ]]",
		`{"氏名":"[[JP_NAME|星見 朝葉]]","ふりがな":"[[JP_NAME|ほしみ あさは]]"}`,
	} {
		jpCheckMarks(t, s)
	}
}

func TestScanTextPlates(t *testing.T) {
	for _, s := range []string{
		"駐車中の[[JP_PLATE|品川 300 あ 12-34]]を確認。",
		"[[JP_PLATE|横浜501た5678]]、[[JP_PLATE|なにわ 30A さ ・123]]です",
		"車両番号: [[JP_PLATE|青空 558 ほ 23-45]]\n",
		"ナンバープレート: [[JP_PLATE|八王子 331 ら 65-43]]。",
		"[[JP_PLATE|尾張小牧 330 わ ・・・3]] / [[JP_PLATE|つくば 580 り ・・21]]",
	} {
		jpCheckMarks(t, s)
	}
}

func TestScanTextConservative(t *testing.T) {
	for _, s := range []string{
		"", "東京都", "住所: 北海道", "東京都新宿区", "東京都港区芝公園", "東京都星空区1-2-3",
		"東京都を旅行しました。大阪府大阪市北区で2泊、京都府京都市へ1泊。",
		"東京都渋谷区で2026-10-12にイベント。", "東京都星雲区雲野町2025-06-18に撮影。",
		"東京都空野区西雲町2丁目を散歩しました。", "東京都空野区西雲町3番線に集合。",
		"住所を入力してください。", "送付先: 000-0000-0000", "住所: 東京都空野区星町 000-0000-0000",
		"const 名前_1 = '月野 美雨'; var pref = '東京都'; version = 1-2-3;",
		"func main() { addr := \"青空市星町1-2-3\" }", "東京都空野区星町1-2-3-4-5",
		"ゲームの主人公は月野美雨。『星野さん、こんにちは！』", "名前は星野朝葉です。", "キャラクターの名前: 星野 朝葉",
		"主人公の氏名: 星野 朝葉", "キャラ名: 星野朝葉", "名前: アリス", "名前: 勇者", "氏名: 未入力", "お名前: 匿名",
		"氏名: 株式会社星空", "フリガナ: カタカナ", "氏名: 山田です。", "星野 朝葉\nホシノ アサハ",
		"品川駅から300m", "青空300あ12-34", "品川 300 お 12-34", "品川300あ00-00", "品川300あ12345",
		"品川300あ12-345", "品川300あ12-34x", "品川300あ12-34-5", "X横浜300あ1234", "東京都300あ12-34",
		"車両番号: 123-4567", "車両番号: 品川 300 12-34", "東京 000-0000-0000", "車両番号: A12B34",
	} {
		jpCheckMarks(t, s)
	}
}

func TestScanTextLongInput(t *testing.T) {
	const address = "東京都星空区月見台1-2-3"
	prefix := strings.Repeat("東京都あいうえお 住所: 未入力\t氏名: \n", 4096) + strings.Repeat("風", 32768) + "\n"
	count := 0
	scanText(prefix+address, func(i, j int, label string) {
		count++
		if i != len(prefix) || j != len(prefix)+len(address) || label != "JP_ADDRESS" {
			t.Fatalf("unexpected %s [%d,%d)", label, i, j)
		}
	})
	if count != 1 {
		t.Fatalf("got %d matches, want 1", count)
	}
}
