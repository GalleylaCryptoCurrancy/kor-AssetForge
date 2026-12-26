# Remote state for the staging environment. Replace <account-id> with the bucket
# created by terraform/bootstrap.
bucket = "kor-assetforge-tfstate-<account-id>"
key    = "staging/terraform.tfstate"
region = "us-east-1"
