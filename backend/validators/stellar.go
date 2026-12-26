package validators

import (
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/stellar/go/strkey"
)

var stellarAssetCodeRegex = regexp.MustCompile(`^[a-zA-Z0-9]{1,12}$`)

// IsValidStellarAddress checks that addr is a valid Stellar Ed25519 public key (G...).
// Time complexity: O(1) (fixed 56-char base32 decode + CRC16 checksum).
func IsValidStellarAddress(addr string) bool {
	return strkey.IsValidEd25519PublicKey(addr)
}

// IsValidAssetCode checks that code is 1-12 ASCII alphanumeric characters per Stellar protocol.
// Time complexity: O(1) (bounded by 12 chars).
func IsValidAssetCode(code string) bool {
	return stellarAssetCodeRegex.MatchString(code)
}

// RegisterStellarValidators registers stellar_address and stellar_asset_code tags on v.
func RegisterStellarValidators(v *validator.Validate) error {
	if err := v.RegisterValidation("stellar_address", func(fl validator.FieldLevel) bool {
		return IsValidStellarAddress(fl.Field().String())
	}); err != nil {
		return err
	}
	return v.RegisterValidation("stellar_asset_code", func(fl validator.FieldLevel) bool {
		return IsValidAssetCode(fl.Field().String())
	})
}
