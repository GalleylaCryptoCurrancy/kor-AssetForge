# ---------------------------------------------------------------------------
# General
# ---------------------------------------------------------------------------

variable "project" {
  description = "Project name used as a prefix for every resource."
  type        = string
  default     = "kor-assetforge"
}

variable "environment" {
  description = "Deployment environment."
  type        = string

  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "environment must be one of: dev, staging, prod."
  }
}

variable "aws_region" {
  description = "Primary AWS region."
  type        = string
  default     = "us-east-1"
}

variable "dr_region" {
  description = "Disaster-recovery region for backup copies and S3 replication. Must differ from aws_region."
  type        = string
  default     = "us-west-2"
}

variable "extra_tags" {
  description = "Additional tags applied to every resource."
  type        = map(string)
  default     = {}
}

# ---------------------------------------------------------------------------
# Network
# ---------------------------------------------------------------------------

variable "vpc_cidr" {
  description = "CIDR block for the VPC."
  type        = string
  default     = "10.20.0.0/16"
}

variable "az_count" {
  description = "Number of availability zones to spread subnets across (>= 2 for RDS/ElastiCache)."
  type        = number
  default     = 2

  validation {
    condition     = var.az_count >= 2 && var.az_count <= 3
    error_message = "az_count must be 2 or 3."
  }
}

variable "single_nat_gateway" {
  description = "Use one NAT gateway for all AZs (cheaper, not AZ-redundant)."
  type        = bool
  default     = true
}

variable "allowed_db_cidr_blocks" {
  description = "Extra CIDR blocks (e.g. VPN/bastion) allowed to reach PostgreSQL and Redis."
  type        = list(string)
  default     = []
}

# ---------------------------------------------------------------------------
# PostgreSQL (RDS)
# ---------------------------------------------------------------------------

variable "db_name" {
  description = "Initial database name."
  type        = string
  default     = "assetforge"
}

variable "db_username" {
  description = "Master username. The password is generated and stored in Secrets Manager by RDS."
  type        = string
  default     = "assetforge"
}

variable "db_engine_version" {
  description = "PostgreSQL major.minor version."
  type        = string
  default     = "15.8"
}

variable "db_instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t4g.micro"
}

variable "db_allocated_storage" {
  description = "Initial storage in GiB."
  type        = number
  default     = 20
}

variable "db_max_allocated_storage" {
  description = "Storage autoscaling ceiling in GiB."
  type        = number
  default     = 100
}

variable "db_multi_az" {
  description = "Run a synchronous standby in a second AZ."
  type        = bool
  default     = false
}

variable "db_backup_retention_days" {
  description = "Automated backup / point-in-time-recovery window in days (1-35)."
  type        = number
  default     = 7

  validation {
    condition     = var.db_backup_retention_days >= 1 && var.db_backup_retention_days <= 35
    error_message = "db_backup_retention_days must be between 1 and 35 (0 would disable PITR)."
  }
}

variable "db_backup_window" {
  description = "Daily UTC window for automated snapshots."
  type        = string
  default     = "03:00-04:00"
}

variable "db_maintenance_window" {
  description = "Weekly UTC maintenance window."
  type        = string
  default     = "sun:04:30-sun:05:30"
}

variable "db_deletion_protection" {
  description = "Block accidental deletion of the database."
  type        = bool
  default     = true
}

# ---------------------------------------------------------------------------
# Redis (ElastiCache)
# ---------------------------------------------------------------------------

variable "redis_engine_version" {
  description = "Redis engine version."
  type        = string
  default     = "7.1"
}

variable "redis_node_type" {
  description = "ElastiCache node type."
  type        = string
  default     = "cache.t4g.micro"
}

variable "redis_num_cache_clusters" {
  description = "Number of nodes (1 primary + replicas). >= 2 enables automatic failover."
  type        = number
  default     = 1
}

variable "redis_snapshot_retention_days" {
  description = "Days to keep daily Redis snapshots (0 disables)."
  type        = number
  default     = 1
}

# ---------------------------------------------------------------------------
# Storage and backups
# ---------------------------------------------------------------------------

variable "static_assets_cors_origins" {
  description = "Origins allowed to fetch from the static-assets bucket."
  type        = list(string)
  default     = ["*"]
}

variable "logical_backup_retention_days" {
  description = "Days to keep pg_dump backups (scripts/backup.sh) in the primary backup bucket."
  type        = number
  default     = 90
}

variable "dr_backup_retention_days" {
  description = "Days to keep backup copies in the DR region."
  type        = number
  default     = 35
}

variable "backup_alert_emails" {
  description = "Email addresses subscribed to backup failure notifications."
  type        = list(string)
  default     = []
}

variable "force_destroy_buckets" {
  description = "Allow terraform destroy to delete non-empty buckets. Never enable in prod."
  type        = bool
  default     = false
}

# ---------------------------------------------------------------------------
# Application access
# ---------------------------------------------------------------------------

variable "eks_oidc_provider_arn" {
  description = "Optional EKS OIDC provider ARN. When set, the app role trusts the backend service account (IRSA)."
  type        = string
  default     = ""
}

variable "k8s_namespace" {
  description = "Kubernetes namespace of the backend service account (IRSA)."
  type        = string
  default     = "assetforge"
}

variable "k8s_service_account" {
  description = "Kubernetes service account name of the backend (IRSA)."
  type        = string
  default     = "assetforge-api"
}
