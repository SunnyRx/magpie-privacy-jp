package detector

import "testing"

func checkValue(t *testing.T, label, before, value, after string) {
	t.Helper()
	raw := before + value + after
	hits := Scan(raw)
	if len(hits) != 1 || hits[0].Label != label || hits[0].Start != len(before) || hits[0].End != len(before)+len(value) {
		t.Errorf("%q: got %+v, want %s on %q only", raw, hits, label, value)
	}
}

func checkUnmatched(t *testing.T, raw string) {
	t.Helper()
	if hits := Scan(raw); len(hits) != 0 {
		t.Errorf("unexpected hit on %q: %+v", raw, hits)
	}
}

func TestFieldValueOffsets(t *testing.T) {
	for _, tc := range []struct {
		label, before, value, after string
	}{
		{"JP_INVOICE", "invoice: ", "T1234567890123", ""},
		{"JP_INVOICE", "invoice_number: ", "T1234567890123", ""},
		{"JP_INVOICE", "Invoice No. ", "T1234567890123", ""},
		{"JP_INVOICE", "invoice-code=", "T1234567890123", ""},
		{"JP_INVOICE", "invoice.id: ", "T1234567890123", ""},
		{"JP_INVOICE", `{"invoice":"`, "T1234567890123", `"}`},
		{"JP_INVOICE", "請求番号：", "T1234567890123", ""},
		{"JP_INVOICE", "𠮷野　ＩＮＶＯＩＣＥ＿ＩＤ：「", "Ｔ１２３４５６７８９０１２３", "」"},
		{"JP_INVOICE", "インボイス登録番号：", "T-1-2345-6789-0123", "。"},
		{"JP_PHONE", "お問い合わせ：", "0120-123-456", ""},
		{"JP_PHONE", "お問合せ：", "090-1234-5678", ""},
		{"JP_PHONE", "問合せ：", "03-1234-5678", ""},
		{"JP_PHONE", "お問い合わせ先：", "0312345678", ""},
		{"JP_PHONE", `{"お問い合わせ":"`, "０３１２３４５６７８", `"}`},
		{"JP_PHONE", "", "0120123456", ""},
		{"JP_PHONE", "", "0570123456", ""},
		{"JP_PHONE", "", "08001234567", ""},
		{"JP_PHONE", "窓口　", "０５７０１２３４５６", "。"},
		{"JP_MY_NUMBER", "個人番号（マイナンバー）：", "1234-5678-9019", ""},
		{"JP_MY_NUMBER", "[個人番号] ", "123456789019", ""},
		{"JP_MY_NUMBER", "𠮷野　［個人番号］：「", "１２３４－５６７８－９０１９", "」"},
		{"JP_POSTAL", "郵便番号（〒）：", "1234567", ""},
		{"JP_POSTAL", `{"郵便番号（〒）":"`, "１２３４５６７", `"}`},
		{"JP_OTP", "認証コード（OTP）：", "654321", ""},
		{"JP_OTP", "認証コード（ＯＴＰ）：\"", "６５４３２１", "\"。"},
		{"JP_LICENSE", "DRIVER_LICENSE_NUMBER: 第 ", "123456789018", "号"},
		{"JP_MY_NUMBER", "myNumber: ", "123456789019", ""},
		{"JP_RESIDENCE", "Residence Card No: ", "AB-01234567-ZZ", ""},
		{"JP_PENSION", "PENSION_NUMBER: ", "1234-567890", ""},
		{"JP_HEALTH", "被保険者記号：", "ABC", ""},
		{"JP_BANK", "BANK_ACCOUNT: ", "1234567", ""},
		{"JP_BANK", "振込先銀行：", "架空信用金庫", ""},
		{"JP_POSTAL", "ZIP_CODE: ", "1234567", ""},
		{"JP_CORPORATE", "CORPORATE_NUMBER: ", "2123400005678", ""},
		{"JP_PLATE", "", "品川 3AC を ・・・3", ""},
	} {
		checkValue(t, tc.label, tc.before, tc.value, tc.after)
	}
}

func TestNonPersonalFields(t *testing.T) {
	for _, raw := range []string{
		"order_id: T1234567890123", "注文番号：T1234567890123", "trace_id=T1234567890123",
		`{"invoice_id":"09012345678"}`, "invoice_id: 0120123456", "invoice: 123-4567",
		"invoice_id: T123456789012", "invoice_number: T12345678901234", "請求番号：T1234567890123x",
		"invoice: T1234567890123円", "invoice: T1234567890123/log", "請求額：T1234567890123",
		"invoiceT1234567890123", "order_invoice: T1234567890123", "invoice_id: 090-1234-5678",
		"お問い合わせ番号：1234567890", "お問い合わせ番号：0120123456", "お問合せ番号：090-1234-5678",
		"問合せ番号：03-1234-5678", "問い合わせ番号：0570123456", "お問い合わせの番号：09012345678",
		"お問い合わせID：09012345678", "受付番号：0120123456", "照会番号：0570123456",
		"お問い合わせ番号：「0570123456」", "お問い合わせ：0120123456円", "お問い合わせ：0120123456/log",
		"注文番号：0120123456", "口座番号：0570123456", "免許証番号：0120123456",
		"id_0120123456", "0570123456円", "0120123456/log", "0312345678", "0901234567",
		"[個人番号] 1234567890190", "郵便番号（〒）：12345678", "認証コード（OTP）：654321円",
		"[注文番号] 123456789019", "[商品コード] 654321", "[受付番号] 0120123456",
	} {
		checkUnmatched(t, raw)
	}
}

func TestFieldHints(t *testing.T) {
	for _, f := range append([]fieldRule{bankName}, fields...) {
		if len(f.hints.words) == 0 {
			t.Errorf("no fast path for %s: %s", f.label, f.re)
		}
	}
	for _, h := range []hints{addressHints, nameHints} {
		if h.matches(&scanInput{text: "ordinary text"}) {
			t.Errorf("unexpected text hint: %v", h)
		}
	}
	// An alternative with no fixed literal must disable the entire filter.
	if !exactHints(`固定|[A-Z]+`).matches(&scanInput{text: "abc"}) {
		t.Error("prefilter discarded a valid alternative")
	}
}

func TestHintCaseSensitivity(t *testing.T) {
	in := scanInput{text: "Key: VALUE"}
	if !exactHints("Key").matches(&in) || exactHints("KEY").matches(&in) {
		t.Error("case-sensitive hints changed the spelling of a literal")
	}
	if bankName.hints.matches(&in) || in.lower != "" {
		t.Error("Japanese bank labels should not need a lowercase copy")
	}
	if !foldedHints(`KEY|固定`).matches(&in) || !foldedHints("value").matches(&in) {
		t.Error("case-insensitive hints discarded mixed-case input")
	}
	if !exactHints("VALUE").matches(&in) || exactHints("value").matches(&in) {
		t.Error("case folding changed the original input")
	}
	checkValue(t, "JP_OTP", "ＯＴＰ：", "１２３４５６", "")
	checkValue(t, "JP_POSTAL", "POSTAL_CODE: ", "1234567", "")
}
