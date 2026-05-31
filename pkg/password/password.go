package password

import "golang.org/x/crypto/bcrypt"

// Hash 使用 bcrypt 算法对密码进行加密
func Hash(password string) (string, error) {
	// 使用 bcrypt 算法加密密码,成本因子设为 12
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Check 验证密码是否正确
func Check(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
