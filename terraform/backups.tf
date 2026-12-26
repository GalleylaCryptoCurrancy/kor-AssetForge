# Backup and disaster-recovery infrastructure (#509).
#
# Layers (see docs/DISASTER_RECOVERY.md):
#   1. RDS automated backups + WAL      -> PITR in the primary region (RPO ~5 min)
#   2. Cross-region automated backups   -> PITR in the DR region (RPO ~minutes)
#   3. AWS Backup daily snapshots       -> copied to a DR-region vault
#   4. pg_dump (scripts/backup.sh)      -> S3, replicated to the DR region
#   5. SNS notifications for failed backup/copy/restore jobs

# ---------------------------------------------------------------------------
# DR region encryption key
# ---------------------------------------------------------------------------

resource "aws_kms_key" "dr" {
  provider = aws.dr

  description             = "${local.name} DR-region backup encryption"
  deletion_window_in_days = 30
  enable_key_rotation     = true
}

resource "aws_kms_alias" "dr" {
  provider = aws.dr

  name          = "alias/${local.name}-dr"
  target_key_id = aws_kms_key.dr.key_id
}

# ---------------------------------------------------------------------------
# 2. Cross-region replication of RDS automated backups (PITR in DR region)
# ---------------------------------------------------------------------------

resource "aws_db_instance_automated_backups_replication" "postgres" {
  provider = aws.dr

  source_db_instance_arn = aws_db_instance.postgres.arn
  kms_key_id             = aws_kms_key.dr.arn
  retention_period       = var.db_backup_retention_days
}

# ---------------------------------------------------------------------------
# 3. AWS Backup: daily snapshots, copied to the DR region
# ---------------------------------------------------------------------------

resource "aws_backup_vault" "primary" {
  name        = "${local.name}-primary"
  kms_key_arn = aws_kms_key.data.arn
}

resource "aws_backup_vault" "dr" {
  provider = aws.dr

  name        = "${local.name}-dr"
  kms_key_arn = aws_kms_key.dr.arn
}

resource "aws_backup_plan" "postgres" {
  name = "${local.name}-postgres"

  rule {
    rule_name         = "daily"
    target_vault_name = aws_backup_vault.primary.name
    schedule          = "cron(0 3 * * ? *)" # 03:00 UTC
    start_window      = 60
    completion_window = 180

    lifecycle {
      delete_after = var.dr_backup_retention_days
    }

    copy_action {
      destination_vault_arn = aws_backup_vault.dr.arn
      lifecycle {
        delete_after = var.dr_backup_retention_days
      }
    }

    recovery_point_tags = {
      Environment = var.environment
      Schedule    = "daily"
    }
  }
}

resource "aws_backup_selection" "postgres" {
  name         = "${local.name}-postgres"
  plan_id      = aws_backup_plan.postgres.id
  iam_role_arn = aws_iam_role.backup.arn
  resources    = [aws_db_instance.postgres.arn]
}

# ---------------------------------------------------------------------------
# 4. Logical backups bucket in the DR region + replication
# ---------------------------------------------------------------------------

resource "aws_s3_bucket" "backups_dr" {
  provider = aws.dr

  bucket        = "${local.name}-backups-dr-${local.account_id}"
  force_destroy = var.force_destroy_buckets

  tags = { Purpose = "backups-dr" }
}

resource "aws_s3_bucket_versioning" "backups_dr" {
  provider = aws.dr

  bucket = aws_s3_bucket.backups_dr.id
  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_public_access_block" "backups_dr" {
  provider = aws.dr

  bucket                  = aws_s3_bucket.backups_dr.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_server_side_encryption_configuration" "backups_dr" {
  provider = aws.dr

  bucket = aws_s3_bucket.backups_dr.id
  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm     = "aws:kms"
      kms_master_key_id = aws_kms_key.dr.arn
    }
    bucket_key_enabled = true
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "backups_dr" {
  provider = aws.dr

  bucket = aws_s3_bucket.backups_dr.id

  rule {
    id     = "expire-replicas"
    status = "Enabled"
    filter {}
    expiration {
      days = var.logical_backup_retention_days
    }
    noncurrent_version_expiration {
      noncurrent_days = 7
    }
  }
}

resource "aws_s3_bucket_replication_configuration" "backups" {
  bucket = aws_s3_bucket.this["backups"].id
  role   = aws_iam_role.replication.arn

  rule {
    id     = "replicate-postgres-backups"
    status = "Enabled"

    filter {
      prefix = "postgres/"
    }

    delete_marker_replication {
      status = "Disabled"
    }

    source_selection_criteria {
      sse_kms_encrypted_objects {
        status = "Enabled"
      }
    }

    destination {
      bucket        = aws_s3_bucket.backups_dr.arn
      storage_class = "STANDARD_IA"

      encryption_configuration {
        replica_kms_key_id = aws_kms_key.dr.arn
      }

      # S3 Replication Time Control: 99.99% of objects replicated in 15 minutes,
      # with metrics for the backup alerts.
      replication_time {
        status = "Enabled"
        time {
          minutes = 15
        }
      }

      metrics {
        status = "Enabled"
        event_threshold {
          minutes = 15
        }
      }
    }
  }

  depends_on = [
    aws_s3_bucket_versioning.this,
    aws_s3_bucket_versioning.backups_dr,
  ]
}

# ---------------------------------------------------------------------------
# 5. Backup failure notifications
# ---------------------------------------------------------------------------

resource "aws_sns_topic" "backup_alerts" {
  name              = "${local.name}-backup-alerts"
  kms_master_key_id = aws_kms_key.data.arn
}

data "aws_iam_policy_document" "backup_alerts" {
  statement {
    actions   = ["SNS:Publish"]
    resources = [aws_sns_topic.backup_alerts.arn]
    principals {
      type        = "Service"
      identifiers = ["backup.amazonaws.com", "events.amazonaws.com"]
    }
  }
}

resource "aws_sns_topic_policy" "backup_alerts" {
  arn    = aws_sns_topic.backup_alerts.arn
  policy = data.aws_iam_policy_document.backup_alerts.json
}

resource "aws_sns_topic_subscription" "backup_alerts_email" {
  for_each = toset(var.backup_alert_emails)

  topic_arn = aws_sns_topic.backup_alerts.arn
  protocol  = "email"
  endpoint  = each.value
}

resource "aws_backup_vault_notifications" "primary" {
  backup_vault_name = aws_backup_vault.primary.name
  sns_topic_arn     = aws_sns_topic.backup_alerts.arn
  backup_vault_events = [
    "BACKUP_JOB_FAILED",
    "BACKUP_JOB_EXPIRED",
    "COPY_JOB_FAILED",
    "RESTORE_JOB_COMPLETED",
  ]
}

# Alarm when S3 replication of logical backups to the DR region falls behind.
resource "aws_cloudwatch_metric_alarm" "backup_replication_latency" {
  alarm_name          = "${local.name}-backup-replication-latency"
  alarm_description   = "Logical backups are not reaching the DR region within 15 minutes"
  namespace           = "AWS/S3"
  metric_name         = "ReplicationLatency"
  statistic           = "Maximum"
  period              = 300
  evaluation_periods  = 3
  threshold           = 900
  comparison_operator = "GreaterThanThreshold"
  treat_missing_data  = "notBreaching"
  alarm_actions       = [aws_sns_topic.backup_alerts.arn]

  dimensions = {
    SourceBucket      = aws_s3_bucket.this["backups"].id
    DestinationBucket = aws_s3_bucket.backups_dr.id
    RuleId            = "replicate-postgres-backups"
  }
}
