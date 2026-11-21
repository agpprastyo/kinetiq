package config

import "testing"

func TestValidateRejectsDefaultSecretsInProduction(t *testing.T) {
	cases := []struct {
		env, secret string
		wantErr     bool
	}{
		{"production", "", true},
		{"production", "test-internal-secret", true},
		{"production", "a-real-secret", false},
		{"development", "test-internal-secret", false},
	}
	for _, tc := range cases {
		err := (&Config{AppEnv: tc.env, AuthInternalSecret: tc.secret}).Validate()
		if (err != nil) != tc.wantErr {
			t.Errorf("env=%q secret=%q: err=%v wantErr=%v", tc.env, tc.secret, err, tc.wantErr)
		}
	}
}
