# Production: multi-AZ, long retention, deletion protection.
environment = "prod"
aws_region  = "us-east-1"
dr_region   = "us-west-2"
vpc_cidr    = "10.30.0.0/16"
az_count    = 3

single_nat_gateway = false

db_instance_class        = "db.m6g.large"
db_allocated_storage     = 100
db_max_allocated_storage = 500
db_multi_az              = true
db_backup_retention_days = 35
db_deletion_protection   = true

redis_node_type               = "cache.m6g.large"
redis_num_cache_clusters      = 3
redis_snapshot_retention_days = 7

logical_backup_retention_days = 90
dr_backup_retention_days      = 35
force_destroy_buckets         = false

static_assets_cors_origins = ["https://assetforge.example"]

# backup_alert_emails = ["oncall@assetforge.example"]
# eks_oidc_provider_arn = "arn:aws:iam::<account-id>:oidc-provider/oidc.eks.us-east-1.amazonaws.com/id/<id>"
