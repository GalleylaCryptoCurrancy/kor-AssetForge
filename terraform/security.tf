# Security groups. Workloads that need the database or cache (Kubernetes
# nodes, backup jobs, bastions) attach the "app" security group.

resource "aws_security_group" "app" {
  name        = "${local.name}-app"
  description = "Attach to workloads that need PostgreSQL/Redis access"
  vpc_id      = module.vpc.vpc_id

  tags = { Name = "${local.name}-app" }
}

resource "aws_vpc_security_group_egress_rule" "app_all" {
  security_group_id = aws_security_group.app.id
  description       = "Allow all outbound traffic"
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}

resource "aws_security_group" "postgres" {
  name        = "${local.name}-postgres"
  description = "PostgreSQL access from application workloads only"
  vpc_id      = module.vpc.vpc_id

  tags = { Name = "${local.name}-postgres" }
}

resource "aws_vpc_security_group_ingress_rule" "postgres_from_app" {
  security_group_id            = aws_security_group.postgres.id
  description                  = "PostgreSQL from app security group"
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = aws_security_group.app.id
}

resource "aws_vpc_security_group_ingress_rule" "postgres_from_cidr" {
  for_each = toset(var.allowed_db_cidr_blocks)

  security_group_id = aws_security_group.postgres.id
  description       = "PostgreSQL from allowed CIDR"
  ip_protocol       = "tcp"
  from_port         = 5432
  to_port           = 5432
  cidr_ipv4         = each.value
}

resource "aws_security_group" "redis" {
  name        = "${local.name}-redis"
  description = "Redis access from application workloads only"
  vpc_id      = module.vpc.vpc_id

  tags = { Name = "${local.name}-redis" }
}

resource "aws_vpc_security_group_ingress_rule" "redis_from_app" {
  security_group_id            = aws_security_group.redis.id
  description                  = "Redis from app security group"
  ip_protocol                  = "tcp"
  from_port                    = 6379
  to_port                      = 6379
  referenced_security_group_id = aws_security_group.app.id
}

resource "aws_vpc_security_group_ingress_rule" "redis_from_cidr" {
  for_each = toset(var.allowed_db_cidr_blocks)

  security_group_id = aws_security_group.redis.id
  description       = "Redis from allowed CIDR"
  ip_protocol       = "tcp"
  from_port         = 6379
  to_port           = 6379
  cidr_ipv4         = each.value
}
