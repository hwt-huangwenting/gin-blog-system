package validation

func ErrorMessages() map[string]string {
	return map[string]string{
		"required": "该字段为必填项",
		"email":    "该字段必须为有效的邮箱地址",
		"min":      "该字段长度不能少于3个字符",
		"max":      "该字段长度不能超过50个字符",
		"password": "密码长度必须为8位",
		"len":      "密码长度必须为8位",
	}
}
