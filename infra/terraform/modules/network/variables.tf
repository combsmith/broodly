variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "GCP region for the serverless egress subnet"
  type        = string
}

variable "environment" {
  description = "Environment name (dev, staging, prod)"
  type        = string
}

variable "serverless_subnet_cidr" {
  description = "CIDR range for the Cloud Run Direct VPC egress subnet (at least a /26)"
  type        = string
  default     = "10.10.0.0/24"

  validation {
    condition = try(
      can(regex("^[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}/[0-9]{1,2}$", var.serverless_subnet_cidr)) &&
      can(cidrhost(var.serverless_subnet_cidr, 0)) &&
      tonumber(split("/", var.serverless_subnet_cidr)[1]) >= 8 &&
      tonumber(split("/", var.serverless_subnet_cidr)[1]) <= 26,
      false
    )
    error_message = "serverless_subnet_cidr must be a valid IPv4 CIDR with a prefix length between /8 and /26 (Direct VPC egress requirement)."
  }
}

variable "private_services_prefix_length" {
  description = "Prefix length of the Private Service Access range reserved for Cloud SQL"
  type        = number
  default     = 16

  validation {
    condition     = var.private_services_prefix_length >= 8 && var.private_services_prefix_length <= 24 && floor(var.private_services_prefix_length) == var.private_services_prefix_length
    error_message = "private_services_prefix_length must be an integer between 8 and 24."
  }
}
