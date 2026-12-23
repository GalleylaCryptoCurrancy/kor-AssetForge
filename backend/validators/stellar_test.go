package validators

import "testing"

func TestIsStellarAddress(t *testing.T) {
	valid := "GCNIPSNVY5VAEAP3YNQWF7ZARHP5FZRE33XJO5CV7RET7XCZX3JGVUPE"
	if !IsStellarAddress(valid) {
		t.Fatalf("expected %s to be valid", valid)
	}
	invalid := []string{
		"",
		"not-an-address",
		// Same address with a corrupted final character (bad checksum).
		"GCNIPSNVY5VAEAP3YNQWF7ZARHP5FZRE33XJO5CV7RET7XCZX3JGVUPA",
		// Secret-key shaped / wrong version byte and length.
		"SCNIPSNVY5VAEAP3YNQWF7ZARHP5FZRE33XJO5CV7RET7XCZX3JGVUPE",
		valid + "A",
	}
	for _, addr := range invalid {
		if IsStellarAddress(addr) {
			t.Fatalf("expected %q to be invalid", addr)
		}
	}
}

func TestIsAssetCode(t *testing.T) {
	for _, code := range []string{"XLM", "USDC", "A", "ABC123456789"} {
		if !IsAssetCode(code) {
			t.Fatalf("expected %q to be a valid asset code", code)
		}
	}
	for _, code := range []string{"", "ABCDEFGHIJKLM", "USD-C", "USD C", "USDC!"} {
		if IsAssetCode(code) {
			t.Fatalf("expected %q to be an invalid asset code", code)
		}
	}
}
