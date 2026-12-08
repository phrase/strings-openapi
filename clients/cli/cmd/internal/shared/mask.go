package shared

// visibleSecretSuffix is how many trailing characters of a secret are shown
// when it is printed, enough to tell tokens apart without exposing them.
const visibleSecretSuffix = 8

// MaskSecret returns a printable form of a secret such as an API access token:
// "***" followed by its last 8 characters. Secrets too short to keep most of
// their characters hidden are masked completely. An empty secret stays empty
// so debug output still shows that none was configured.
func MaskSecret(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) < 2*visibleSecretSuffix {
		return "***"
	}
	return "***" + secret[len(secret)-visibleSecretSuffix:]
}
