# Staging: production topology at reduced size.
environment = "staging"
aws_region  = "us-east-1"
dr_region   = "us-west-2"
vpc_cidr    = "10.20.0.0/16"

single_nat_gateway = true

db_instance_class        = "db.t4g.small"
db_allocated_storage     = 20
db_max_allocated_storage = 100
db_multi_az              = false
db_backup_retention_days = 7
db_deletion_protection   = true

redis_node_type               = "cache.t4g.small"
redis_num_cache_clusters      = 2
redis_snapshot_retention_days = 1

logical_backup_retention_days = 30
dr_backup_retention_days      = 14
force_destroy_buckets         = false

static_assets_cors_origins = ["https://staging.assetforge.example"]
