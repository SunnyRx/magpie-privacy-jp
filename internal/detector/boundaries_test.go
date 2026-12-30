package detector

import "testing"

func TestIDWordBoundaries(t *testing.T) {
	for _, before := range []string{
		"He said ", "Contact David: ", "Android: ", "debug: ", "大型 ", "食品 ",
	} {
		checkValue(t, "JP_PHONE", before, "090-1234-5678", "")
	}
	checkValue(t, "JP_PHONE", "COVID ", "0120-123-456", "")
	checkValue(t, "JP_MY_NUMBER", "valid ", "1234-5678-9018", "")
	checkValue(t, "JP_RESIDENCE", "valid ", "AB12345678CD", "")
	checkValue(t, "JP_INVOICE", "paid: ", "T1234567890123", "")
	checkValue(t, "JP_POSTAL", "paid ", "123-4567", " Tokyo")
	checkValue(t, "JP_POSTAL", "rapid ", "123-4567", " 東京都")
	checkUnmatched(t, "paid 123-4567")
	checkUnmatched(t, "rapid 123-4567")
	for _, key := range []string{
		"id", "bug", "trace_id", "order_id", "foo_id", "itemNumber", "型番", "型番号", "型式", "型コード", "品番", "品ID", "品No.",
	} {
		checkUnmatched(t, key+"：090-1234-5678")
	}
}

func TestPhoneWordBoundaries(t *testing.T) {
	for _, key := range []string{"hotel", "intel", "hostel", "automobile", "microphone", "stemcell", "carfax"} {
		checkUnmatched(t, key+": 0312345678")
	}
	for _, raw := range []string{"hotel09012345678", "intel0312345678", "tel09012345678", "tel0312345678", "phone090-1234-5678", "hotel(03)1234-5678"} {
		checkUnmatched(t, raw)
	}
	for _, before := range []string{"tel: ", "telephone: ", "fax: ", "mobile_number=", "cell: ", "home_phone: ", "電話", "電話番：", "電話番号："} {
		checkValue(t, "JP_PHONE", before, "0312345678", "")
	}
	checkValue(t, "JP_PHONE", "TEL", "(03)1234-5678", "")
	checkValue(t, "JP_PHONE", "電話：", "+81-90-1234-5678", "")
	checkValue(t, "JP_PHONE", "tel:", "+81-90-1234-5678", "")
	checkValue(t, "JP_PHONE", "TEL", "+81-90-1234-5678", "")
	checkValue(t, "JP_PHONE", "電話：", "03-1234-5678", "")
}

func TestTicketSeparators(t *testing.T) {
	for _, raw := range []string{
		"注文番号（09012345678）", "注文番号（090-1234-5678）", "お問い合わせ番号（0120-123-456）",
		"order_id(090-1234-5678)", "注文番号[090-1234-5678]", "お問い合わせ番号[0120-123-456]",
		"お問い合わせ番号 => 0120-123-456", "お問い合わせ番号 -> 0120-123-456", "お問い合わせ番号→0120-123-456",
		"問合せコード⇒09012345678", "お問合せNo.［090-1234-5678］", "お問い合わせID（090-1234-5678）",
	} {
		checkUnmatched(t, raw)
	}
	checkValue(t, "JP_PHONE", "お問い合わせ（", "0120-123-456", "）")
	checkValue(t, "JP_PHONE", "お問合せ（", "090-1234-5678", "）")
	checkValue(t, "JP_PHONE", "お問い合わせ（", "0312345678", "）")
	checkUnmatched(t, "お問い合わせ番号（0312345678）")
	checkValue(t, "JP_PHONE", "お問い合わせ：", "0120-123-456", "")
	checkValue(t, "JP_PHONE", "お問合せ：", "090-1234-5678", "")
}

func TestInvoiceContext(t *testing.T) {
	for _, before := range []string{
		"請求ID：", "請求No. ", "請求コード：", "invoice #", "invoice - ", "請求番号 - ",
		"invoice_number→", "請求番号⇒", "請求IDは", "INVOICE_ID => ", "billing_invoice: ", "invoice-",
	} {
		checkValue(t, "JP_INVOICE", before, "T1234567890123", "")
		checkUnmatched(t, before+"090-1234-5678")
	}
	checkValue(t, "JP_INVOICE", "invoice(", "T1234567890123", ")")
	checkValue(t, "JP_INVOICE", "請求番号［", "Ｔ１２３４５６７８９０１２３", "］")
	checkUnmatched(t, "invoiceT1234567890123")
	checkUnmatched(t, "trace_id→T1234567890123")
	checkUnmatched(t, "order_invoice-T1234567890123")
	checkUnmatched(t, "build-T1234567890123")
	checkUnmatched(t, "注文番号（T1234567890123）")
}

func TestEnglishFieldBoundaries(t *testing.T) {
	for _, raw := range []string{
		"dummy_number: 123456789019", "dummyNumber: 123456789019", "my_number123456789019",
		"bootp1234", "bootp: 1234", "otp1234", "123456: otp_timeout", "123456: OTP2", "123456: OTPs",
		"xdriver_license_number: 123456789019", "xresidence_card: AB-01234567-ZZ", "xpension_number: 1234-567890",
		"xbank_account: 1234567", "xpostal_code: 1234567", "xzip_code: 1234567", "xcorporate_number: 2123400005678",
		"xSMSコード: 123456", "123456: SMSコード_debug", "bank_account1234567", "zip_code1234567",
	} {
		checkUnmatched(t, raw)
	}
	checkValue(t, "JP_OTP", "", "123456", "がOTPです")
	checkValue(t, "JP_OTP", "", "123456", ": OTP")
	checkValue(t, "JP_OTP", "", "123456", ":OTP")
	checkValue(t, "JP_OTP", "", "123456", "がSMSコードです")
	checkValue(t, "JP_OTP", "OTP: ", "123456", "")
	checkValue(t, "JP_OTP", "SMSコード: ", "123456", "")
	checkValue(t, "JP_MY_NUMBER", "個人番号", "123456789019", "")
	checkValue(t, "JP_MY_NUMBER", "PROFILE_MY_NUMBER: ", "123456789019", "")
	checkValue(t, "JP_POSTAL", "〒", "1234567", "")
}

func TestBankNameBoundaries(t *testing.T) {
	checkValue(t, "JP_BANK", "銀行名：", "空想銀行", "")
	checkValue(t, "JP_BANK", "支店名は", "架空支店", "です。")
	checkValue(t, "JP_BANK", `{"金融機関名":"`, "青空信用組合", `"}`)
	checkUnmatched(t, "銀行名を入力して空想銀行")
	checkUnmatched(t, "銀行名を選択して空想銀行")
	checkUnmatched(t, "銀行名：空想銀行_extra")
	checkUnmatched(t, "支店名：架空支店123")
}

func TestBankHeadingsAndInstructions(t *testing.T) {
	for _, raw := range []string{
		"銀行名・支店名・口座番号", "金融機関名・支店名・口座番号をご入力ください",
		"銀行名と支店名をご記入ください", "銀行名または支店名を確認してください",
		"支店名・出張所名", "振込先銀行の支店名", "銀行名の確認後に空想銀行", "銀行名は未入力で空想銀行",
		"銀行名空想銀行", "銀行名：空想銀行名", "支店名：架空支店名", "支店名：東京本店名", "支店名：架空出張所名",
		"銀行名：・空想銀行", "銀行名 を空想銀行", "銀行名 振込先銀行", "銀行名：お振込先銀行",
		"銀行名：または空想銀行", "銀行名 および空想銀行", "銀行名：ご記入後に空想銀行", "銀行名：確認後に空想銀行",
	} {
		checkUnmatched(t, raw)
	}
	checkValue(t, "JP_BANK", "銀行名を入力して銀行名：", "空想銀行", "")
}

func TestBankKanaPrefixes(t *testing.T) {
	checkValue(t, "JP_BANK", "金融機関名：", "のと共栄信用金庫", "")
	checkValue(t, "JP_BANK", "銀行名：", "のぞみ信用組合", "")
	for _, name := range []string{"ときわ台支店", "ときわ支店", "やよい支店", "のぞみ支店", "青空・中央支店"} {
		checkValue(t, "JP_BANK", "支店名：", name, "")
	}
}

func TestBankLabelInsideRejectedValue(t *testing.T) {
	for _, gap := range []string{" ", "　", "\t"} {
		checkValue(t, "JP_BANK", "銀行名"+gap+"振込先銀行：", "三菱UFJ銀行", "")
	}
	checkValue(t, "JP_BANK", "【銀行名】の振込先銀行：", "三菱UFJ銀行", "")
	checkValue(t, "JP_BANK", "銀行名は別の振込先銀行：", "三菱UFJ銀行", "")
	checkValue(t, "JP_BANK", "銀行名は未入力で銀行名：", "空想銀行", "")
	checkValue(t, "JP_BANK", "【銀行名】・支店名：", "渋谷支店", "")
	checkValue(t, "JP_BANK", "（銀行名）・支店名：", "渋谷支店", "")
	checkValue(t, "JP_BANK", "【銀行名】を入力して銀行名：", "空想銀行", "")
	checkValue(t, "JP_BANK", "銀行名 振込先銀行 振込先銀行：", "三菱ＵＦＪ銀行", "。")
	checkValue(t, "JP_BANK", "銀行名 振込先銀行：", "三菱UFJ銀行", " dummy_number: 123456789019 bootp1234")
	checkUnmatched(t, "銀行名 振込先銀行 dummy_number: 123456789019 bootp1234")
}

func TestBankNameSeparators(t *testing.T) {
	for _, before := range []string{
		"[銀行名] ", "【銀行名】", "（銀行名）", "銀行名 ", "銀行名\t", "銀行名が", "銀行名：", "銀行名=",
		"銀行名 := ", "銀行名 => ", "銀行名->", "銀行名⇒", "銀行名→", "「銀行名」", "**銀行名**：",
	} {
		checkValue(t, "JP_BANK", before, "空想銀行", "")
	}
	checkValue(t, "JP_BANK", `{"銀行名":"`, "空想銀行", `"}`)
	checkValue(t, "JP_BANK", "銀行名は", "空想銀行", "です")
	for _, name := range []string{"みずほ銀行", "りそな銀行", "あおぞら銀行", "ゆうちょ銀行", "きらぼし銀行", "みなと銀行"} {
		checkValue(t, "JP_BANK", "銀行名：", name, "")
	}
}

func TestHyphenatedOTPBoundaries(t *testing.T) {
	for _, raw := range []string{
		"1234-5678: OTP", "2026-1234: OTP", "order-123456: OTP", "--123456: OTP", "ｏｒｄｅｒ－１２３４５６：ＯＴＰ",
		"-1234: OTP", "error -1234: OTP", "注文-123456: OTP", "商品-123456: OTP", "－１２３４５６：ＯＴＰ",
	} {
		checkUnmatched(t, raw)
	}
	checkValue(t, "JP_OTP", "- ", "123456", ": OTP")
	checkValue(t, "JP_PHONE", "電話-", "090-1234-5678", "")
	checkValue(t, "JP_OTP", "", "123-456", ": OTP")
	checkValue(t, "JP_OTP", "認証コード：", "123-456", "")
	checkValue(t, "JP_OTP", "", "１２３－４５６", "：ＯＴＰ")
}
