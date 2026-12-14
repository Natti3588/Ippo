# VPC オリジンを作ると AWS がこの VPC に作成する。管理は AWS に任せる。
data "aws_security_group" "cloudfront_vpc_origin" {
  name   = "CloudFront-VPCOrigins-Service-SG"
  vpc_id = aws_vpc.main.id

  depends_on = [aws_cloudfront_vpc_origin.alb]
}

resource "aws_security_group" "alb" {
  name        = "ippo-alb-sg"
  description = "ALB. Allow 443 from CloudFront only"
  vpc_id      = aws_vpc.main.id

  tags = { Name = "ippo-alb-sg" }
}

resource "aws_vpc_security_group_ingress_rule" "alb_from_vpc_origin" {
  security_group_id            = aws_security_group.alb.id
  description                  = "HTTPS from CloudFront VPC origins"
  referenced_security_group_id = data.aws_security_group.cloudfront_vpc_origin.id
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
}

resource "aws_vpc_security_group_egress_rule" "alb_all" {
  security_group_id = aws_security_group.alb.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

resource "aws_security_group" "frontend" {
  name        = "ippo-frontend-sg"
  description = "Next.js. Allow 3000 from ALB only"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "ippo-frontend-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "frontend_from_alb" {
  security_group_id            = aws_security_group.frontend.id
  referenced_security_group_id = aws_security_group.alb.id
  ip_protocol                  = "tcp"
  from_port                    = 3000
  to_port                      = 3000
}

# ECR・CloudWatch Logs・Secrets Manager へ出る。アプリ用プライベートサブネットから NAT インスタンスを経由。
resource "aws_vpc_security_group_egress_rule" "frontend_all" {
  security_group_id = aws_security_group.frontend.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

resource "aws_security_group" "backend" {
  name        = "ippo-backend-sg"
  description = "Go API. Allow 8080 from ALB only"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "ippo-backend-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "backend_from_alb" {
  security_group_id            = aws_security_group.backend.id
  referenced_security_group_id = aws_security_group.alb.id
  ip_protocol                  = "tcp"
  from_port                    = 8080
  to_port                      = 8080
}

resource "aws_vpc_security_group_egress_rule" "backend_all" {
  security_group_id = aws_security_group.backend.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

# Go API からだけ。Next.js からも ALB からも通さない。
resource "aws_security_group" "rds" {
  name        = "ippo-rds-sg"
  description = "RDS. Allow 3306 from Go API only"
  vpc_id      = aws_vpc.main.id

  tags = { Name = "ippo-rds-sg" }
}

resource "aws_vpc_security_group_ingress_rule" "rds_from_backend" {
  security_group_id            = aws_security_group.rds.id
  referenced_security_group_id = aws_security_group.backend.id
  ip_protocol                  = "tcp"
  from_port                    = 3306
  to_port                      = 3306
}

resource "aws_security_group" "nat" {
  name        = "ippo-nat-sg"
  description = "NAT instance. Allow 443 from app subnets only"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "ippo-nat-sg"
  }
}

# ECS が外へ出る通信は HTTPS だけ。SSH は開けない。中の確認は SSM で行う。
resource "aws_vpc_security_group_ingress_rule" "nat_from_frontend" {
  security_group_id            = aws_security_group.nat.id
  description                  = "HTTPS from Next.js tasks"
  referenced_security_group_id = aws_security_group.frontend.id
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
}

resource "aws_vpc_security_group_ingress_rule" "nat_from_backend" {
  security_group_id            = aws_security_group.nat.id
  description                  = "HTTPS from Go API tasks"
  referenced_security_group_id = aws_security_group.backend.id
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
}

# 中継する通信と、起動時の dnf・SSM エージェントが使う。
resource "aws_vpc_security_group_egress_rule" "nat_https" {
  security_group_id = aws_security_group.nat.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
}

resource "aws_vpc_security_group_egress_rule" "nat_http" {
  security_group_id = aws_security_group.nat.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "tcp"
  from_port         = 80
  to_port           = 80
}
