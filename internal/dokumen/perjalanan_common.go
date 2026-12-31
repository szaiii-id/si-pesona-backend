package dokumen

import "strings"

const perjalananMarginSide = 1417
const perjalananMarginTB = 794
const perjalananDocWidth = 9072
const perjalananSignSpace = 840

func identitasPegawaiLine(label, nomor string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "NIP"
	}
	if strings.EqualFold(strings.TrimSuffix(label, "."), "NIP") {
		label = "NIP."
	}
	n := strings.TrimSpace(FormatNIPIndo(nomor))
	if n == "" {
		return label
	}
	return label + " " + n
}

func teksOpsional(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}
