package hash

import "golang.org/x/crypto/bcrypt"

// HashPassword meng-hash plain password menggunakan bcrypt.
// Return: hash string yang siap disimpan ke database.
func HashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword membandingkan plain password dengan hash dari database.
// Return: true kalau cocok, false kalau tidak.
func CheckPassword(plain, hashed string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain))
	return err == nil
}
