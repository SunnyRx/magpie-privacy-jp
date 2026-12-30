// Package detector finds Japanese personal information without network or file I/O.
package detector

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Span is a half-open UTF-8 byte range into the ORIGINAL text.
type Span struct {
	Start, End int
	Label      string
	Score      float32
}

const (
	labelMyNumber  = "JP_MY_NUMBER"
	labelPhone     = "JP_PHONE"
	labelPostal    = "JP_POSTAL"
	labelAddress   = "JP_ADDRESS"
	labelName      = "JP_NAME"
	labelBank      = "JP_BANK"
	labelOTP       = "JP_OTP"
	labelResidence = "JP_RESIDENCE"
	labelLicense   = "JP_LICENSE"
	labelPension   = "JP_PENSION"
	labelHealth    = "JP_HEALTH"
	labelPlate     = "JP_PLATE"
	labelCorporate = "JP_CORPORATE"
	labelInvoice   = "JP_INVOICE"
)

type emit func(start, end int, label string)

func digit(r rune) bool { return r >= '0' && r <= '9' || r >= '０' && r <= '９' }

func decimal(ch byte) bool { return ch >= '0' && ch <= '9' }

func capture(re *regexp.Regexp, match []int, name string) (start, end int) {
	i := 2 * re.SubexpIndex(name)
	return match[i], match[i+1]
}

func asciiIdent(r rune) bool {
	return r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// Only fold characters used by Japanese forms. NFKC over the whole input could
// change names, compatibility kanji, and the length of a katakana sequence.
func folded(src string, pos int, r rune) rune {
	switch {
	case r >= '！' && r <= '～':
		return r - 0xfee0
	case r == '　' || r == '\u00a0' || r == '\u202f':
		return ' '
	case r == '‐' || r == '‑' || r == '‒' || r == '–' || r == '—' || r == '−' || r == '﹣':
		return '-'
	case r == 'ー' || r == 'ｰ':
		before, _ := utf8.DecodeLastRuneInString(src[:pos])
		after, _ := utf8.DecodeRuneInString(src[pos+utf8.RuneLen(r):])
		if digit(before) && digit(after) {
			return '-'
		}
	}
	return r
}

func normalize(src string) string {
	var b strings.Builder
	from := 0
	for i, r := range src {
		if r < utf8.RuneSelf {
			continue
		}
		f := folded(src, i, r)
		if f == r {
			continue
		}
		if from == 0 {
			b.Grow(len(src))
		}
		b.WriteString(src[from:i])
		b.WriteRune(f)
		from = i + utf8.RuneLen(r)
	}
	if from == 0 {
		return src
	}
	b.WriteString(src[from:])
	return b.String()
}

// rawCursor maps monotonically increasing normalized byte offsets back to the
// original UTF-8 text without building a per-byte index map.
type rawCursor struct {
	raw     string
	rawPos  int
	normPos int
}

func (c *rawCursor) advance(until int) int {
	for c.normPos < until && c.rawPos < len(c.raw) {
		r, size := utf8.DecodeRuneInString(c.raw[c.rawPos:])
		if folded(c.raw, c.rawPos, r) != r {
			c.normPos++
		} else {
			c.normPos += size
		}
		c.rawPos += size
	}
	return c.rawPos
}

func (c *rawCursor) runeAt(normOffset int) rune {
	r, _ := utf8.DecodeRuneInString(c.raw[c.advance(normOffset):])
	return r
}

// The ranges are sorted and disjoint. Walk both strings once, even for a
// document made entirely of full-width text. No per-byte index map is needed.
func restoreOffsets(raw string, hits []Span) {
	cur := rawCursor{raw: raw}
	for i := range hits {
		hits[i].Start = cur.advance(hits[i].Start)
		hits[i].End = cur.advance(hits[i].End)
	}
}

func containsOne(s string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(s, word) {
			return true
		}
	}
	return false
}

// maxDigitRun is the longest contiguous ASCII digit run, capped at 13.
func maxDigitRun(s string) int {
	current, longest := 0, 0
	for i := 0; i < len(s); i++ {
		if !decimal(s[i]) {
			current = 0
			continue
		}
		current++
		if current > longest {
			longest = current
			if longest == 13 {
				break
			}
		}
	}
	return longest
}

// Scan returns ordered matches. Scores describe rule hits, not a calibrated
// probability of identity. Magpie applies the user's switches to these labels.
func Scan(raw string) []Span {
	if raw == "" {
		return nil
	}
	s := normalize(raw)
	var found []Span
	add := func(start, end int, label string) {
		if start >= 0 && end > start && end <= len(s) {
			found = append(found, Span{start, end, label, 0.99})
		}
	}
	run := maxDigitRun(s)
	in := scanInput{raw: raw, text: s}
	scanNumbers(&in, run, add)
	scanBankNames(&in, add)
	if hasTextHint(&in, run) {
		scanText(s, add)
	}
	if len(found) == 0 {
		return nil
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].Start != found[j].Start {
			return found[i].Start < found[j].Start
		}
		return found[i].End > found[j].End
	})
	out := found[:0]
	for _, h := range found {
		if len(out) == 0 || h.Start >= out[len(out)-1].End {
			out = append(out, h)
		}
	}
	if len(raw) != len(s) {
		restoreOffsets(raw, out)
	}
	return out
}
