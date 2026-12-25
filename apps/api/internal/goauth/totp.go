package goauth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 TOTP requires HMAC-SHA1 for authenticator app compatibility
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	totpPeriod       = 30
	totpDigits       = 6
	totpSkew         = 1
	totpSecretBytes  = 20
	backupCodeCount  = 10
	twoFactorCookie  = "better-auth.two_factor"
	twoFactorTTL     = 5 * time.Minute
	maxTwoFactorFail = 5
	twoFactorLockTTL = 5 * time.Minute
)

func encryptionKey() [32]byte {
	secret := os.Getenv("BETTER_AUTH_SECRET")
	if secret == "" {
		secret = "kinetiq-dev-fallback-secret-do-not-use-in-prod"
	}
	return sha256.Sum256([]byte(secret))
}

func encryptSecret(plaintext string) (string, error) {
	key := encryptionKey()
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return "v1:" + base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptSecret(ciphertext string) (string, error) {
	raw := strings.TrimPrefix(ciphertext, "v1:")
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	key := encryptionKey()
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, payload := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, payload, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func generateTOTPSecret() (string, error) {
	b := make([]byte, totpSecretBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func buildTOTPURI(email, secret string) string {
	label := url.PathEscape("Kinetiq:" + email)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", "Kinetiq")
	q.Set("algorithm", "SHA1")
	q.Set("digits", strconv.Itoa(totpDigits))
	q.Set("period", strconv.Itoa(totpPeriod))
	return fmt.Sprintf("otpauth://totp/%s?%s", label, q.Encode())
}

func generateTOTPCode(b32Secret string, t time.Time) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(b32Secret)))
	if err != nil {
		return "", err
	}
	counter := uint64(t.Unix() / totpPeriod)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	otp := code % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

func verifyTOTPCode(b32Secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return false
	}
	for delta := -totpSkew; delta <= totpSkew; delta++ {
		t := now.Add(time.Duration(delta*totpPeriod) * time.Second)
		expected, err := generateTOTPCode(b32Secret, t)
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(code), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func generateBackupCodes() ([]string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codes := make([]string, backupCodeCount)
	buf := make([]byte, 8)
	for i := range codes {
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		var b strings.Builder
		for j, v := range buf {
			if j == 4 {
				b.WriteByte('-')
			}
			b.WriteByte(alphabet[int(v)%len(alphabet)])
		}
		codes[i] = b.String()
	}
	return codes, nil
}

func signTwoFactorCookie(userID string, expiresAt time.Time) string {
	payload := fmt.Sprintf("%s|%d", userID, expiresAt.Unix())
	key := encryptionKey()
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "|" + sig
}

func verifyTwoFactorCookie(val string, now time.Time) (string, bool) {
	parts := strings.Split(val, "|")
	if len(parts) != 3 {
		return "", false
	}
	userID, expStr, sig := parts[0], parts[1], parts[2]
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || now.Unix() > expUnix || userID == "" {
		return "", false
	}
	expected := signTwoFactorCookie(userID, time.Unix(expUnix, 0))
	if subtle.ConstantTimeCompare([]byte(val), []byte(expected)) != 1 {
		return "", false
	}
	_ = sig
	return userID, true
}
