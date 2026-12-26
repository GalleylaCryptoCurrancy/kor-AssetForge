# kor-AssetForge infrastructure (#508).
#
# One root module, three environments. Select an environment with its backend
# config and variable file:
#
#   terraform init  -backend-config=environments/prod/backend.hcl
#   terraform plan  -var-file=environments/prod/terraform.tfvars
#
# See docs/INFRASTRUCTURE.md.

terraform {
  required_version = ">= 1.10.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.80"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }

  # Partial configuration: bucket/key/region come from
  # environments/<env>/backend.hcl so each environment has isolated state.
  # use_lockfile enables native S3 state locking (Terraform >= 1.10).
  backend "s3" {
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = local.common_tags
  }
}

# Disaster-recovery region: backup copies and replicated objects live here so a
# regional outage cannot take out both the database and its backups (#509).
provider "aws" {
  alias  = "dr"
  region = var.dr_region

  default_tags {
    tags = local.common_tags
  }
}

data "aws_caller_identity" "current" {}

data "aws_availability_zones" "available" {
  state = "available"
}

locals {
  name       = "${var.project}-${var.environment}"
  account_id = data.aws_caller_identity.current.account_id
  azs        = slice(data.aws_availability_zones.available.names, 0, var.az_count)

  common_tags = merge(
    {
      Project     = var.project
      Environment = var.environment
      ManagedBy   = "terraform"
      Repository  = "parkerwinner/kor-AssetForge"
    },
    var.extra_tags,
  )
}
