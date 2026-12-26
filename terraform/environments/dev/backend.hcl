# Remote state for the dev environment. Replace <account-id> with the bucket
# created by terraform/bootstrap.
bucket = "kor-assetforge-tfstate-<account-id>"
key    = "dev/terraform.tfstate"
region = "us-east-1"
