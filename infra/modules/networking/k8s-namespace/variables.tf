variable "name" {
  type        = string
  description = "Namespace name."
}

variable "labels" {
  type    = map(string)
  default = {}
}
