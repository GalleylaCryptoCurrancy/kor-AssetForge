# Development: smallest footprint, easy teardown.
environment = "dev"
aws_region  = "us-east-1"
dr_region   = "us-west-2"
vpc_cidr    = "10.10.0.0/16"

single_nat_gateway = true

db_instance_class        = "db.t4g.micro"
db_allocated_storage     = 20
db_max_allocated_storage = 50
db_multi_az              = false
db_backup_retention_days = 3
db_deletion_protection   = false

redis_node_type               = "cache.t4g.micro"
redis_num_cache_clusters      = 1
redis_snapshot_retention_days = 0

logical_backup_retention_days = 14
dr_backup_retention_days      = 7
force_destroy_buckets         = true

static_assets_cors_origins = ["http://localhost:3000"]
