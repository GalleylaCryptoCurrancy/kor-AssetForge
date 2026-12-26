output "vpc_id" {
  description = "VPC ID."
  value       = module.vpc.vpc_id
}

output "private_subnet_ids" {
  description = "Private subnets for application workloads / Kubernetes nodes."
  value       = module.vpc.private_subnets
}

output "app_security_group_id" {
  description = "Attach to workloads that need PostgreSQL and Redis."
  value       = aws_security_group.app.id
}

output "app_role_arn" {
  description = "IAM role for the backend (annotate the service account with it when using IRSA)."
  value       = aws_iam_role.app.arn
}

output "postgres_endpoint" {
  description = "PostgreSQL host:port."
  value       = aws_db_instance.postgres.endpoint
}

output "postgres_master_secret_arn" {
  description = "Secrets Manager ARN holding the RDS master credentials."
  value       = aws_db_instance.postgres.master_user_secret[0].secret_arn
}

output "database_url_template" {
  description = "DATABASE_URL template; substitute the password from postgres_master_secret_arn."
  value       = "postgresql://${var.db_username}:<password>@${aws_db_instance.postgres.endpoint}/${var.db_name}?sslmode=require"
}

output "redis_primary_endpoint" {
  description = "Redis primary endpoint (TLS, AUTH required)."
  value       = aws_elasticache_replication_group.redis.primary_endpoint_address
}

output "redis_auth_secret_arn" {
  description = "Secrets Manager ARN holding the Redis AUTH token."
  value       = aws_secretsmanager_secret.redis_auth.arn
}

output "static_assets_bucket" {
  description = "S3 bucket for static assets and uploads."
  value       = aws_s3_bucket.this["static_assets"].id
}

output "backups_bucket" {
  description = "Primary-region S3 bucket for logical backups (BACKUP_S3_BUCKET)."
  value       = aws_s3_bucket.this["backups"].id
}

output "backups_dr_bucket" {
  description = "DR-region replica of the backups bucket (BACKUP_S3_DR_BUCKET)."
  value       = aws_s3_bucket.backups_dr.id
}

output "backup_vault_dr" {
  description = "AWS Backup vault in the DR region holding daily snapshot copies."
  value       = aws_backup_vault.dr.name
}

output "backup_alerts_topic_arn" {
  description = "SNS topic for backup failure notifications."
  value       = aws_sns_topic.backup_alerts.arn
}
