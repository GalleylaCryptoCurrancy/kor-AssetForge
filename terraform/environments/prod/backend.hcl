# Remote state for the prod environment. Replace <account-id> with the bucket
# created by terraform/bootstrap.
bucket = "kor-assetforge-tfstate-<account-id>"
key    = "prod/terraform.tfstate"
region = "us-east-1"
