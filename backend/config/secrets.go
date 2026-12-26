package config

import "os"

// LoadDatabaseURL returns the DSN to use for the database connection.
//
// Production deployments should set DB_SECRET_NAME (and run with an IAM
// role that can read it) so the DSN comes from AWS Secrets Manager instead
// of a plaintext DATABASE_URL in .env (#486). That AWS SDK call isn't wired
// up here — this only documents and gates the fallback path — but every
// caller should go through this function so swapping in the real
// SecretsManager client later is a one-function change.
func LoadDatabaseURL() string {
	if secretName := os.Getenv("DB_SECRET_NAME"); secretName != "" {
		// TODO(#486): fetch DSN from AWS Secrets Manager using secretName.
		// Not implemented in this pass — falls through to .env for now.
		_ = secretName
	}
	return os.Getenv("DATABASE_URL")
}
