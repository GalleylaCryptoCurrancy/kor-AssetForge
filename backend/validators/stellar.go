package validators

import (
	"encoding/base32"
	"strings"

	validatorpkg "github.com/go-playground/validator/v10"
)

// Stellar account IDs are StrKey-encoded: a version byte (48, rendered as
// the leading 'G'), a 32-byte Ed25519 public key and a 2-byte CRC16-XModem
// checksum, base32-encoded without padding (56 characters, 35 raw bytes).
const (
	stellarAddressLength  = 56
	stellarRawLength      = 35
	stellarVersionByte    = 48 // 'G' account ID
	stellarChecksumLength = 2
)

// IsStellarAddress reports whether value is a syntactically valid Stellar
// account address, including its StrKey checksum. It deliberately does not
// check whether the account exists on the network.
func IsStellarAddress(value string) bool {
	addr := strings.TrimSpace(value)
	if len(addr) != stellarAddressLength {
		return false
	}
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(addr)
	if err != nil || len(raw) != stellarRawLength {
		return false
	}
	if raw[0] != stellarVersionByte {
		return false
	}
	payload, checksum := raw[:len(raw)-stellarChecksumLength], raw[len(raw)-stellarChecksumLength:]
	expected := crc16XModem(payload)
	return checksum[0] == byte(expected) && checksum[1] == byte(expected>>8)
}

// IsAssetCode reports whether value is a valid Stellar asset code:
// 1-12 alphanumeric characters.
func IsAssetCode(value string) bool {
	code := strings.TrimSpace(value)
	if len(code) < 1 || len(code) > 12 {
		return false
	}
	for _, r := range code {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// StellarAddress is the go-playground/validator func behind the
// "stellar_address" tag.
func StellarAddress(fl validatorpkg.FieldLevel) bool {
	addr, ok := fl.Field().Interface().(string)
	return ok && IsStellarAddress(addr)
}

// AssetCode is the go-playground/validator func behind the "asset_code" tag.
func AssetCode(fl validatorpkg.FieldLevel) bool {
	code, ok := fl.Field().Interface().(string)
	return ok && IsAssetCode(code)
}

// Register installs the stellar_address and asset_code tags on v. Call it
// once per validator instance; registering the same tag twice returns an
// error from go-playground/validator.
func Register(v *validatorpkg.Validate) error {
	// Attempt both tags even if one is already registered (e.g. by
	// validator.Init on gin's binding engine), so a duplicate
	// stellar_address does not leave asset_code unregistered.
	err := v.RegisterValidation("stellar_address", StellarAddress)
	if assetErr := v.RegisterValidation("asset_code", AssetCode); err == nil {
		err = assetErr
	}
	return err
}

func crc16XModem(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
