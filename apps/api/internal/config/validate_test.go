package config

import "testing"

func TestValidateRejectsDefaultSecretsInProduction(t *testing.T) {
	cases := []struct {
		env, secret string
		wantErr     bool
	}{
		{"production", "", true},
		{"production", "test-internal-secret", true},
		{"production", "changeme_internal_auth_secret_kinetiq_min_32_chars", true},
		{"production", "a-real-secret", false},
		{"development", "test-internal-secret", false},
		{"development", "changeme_internal_auth_secret_kinetiq_min_32_chars", false},
	}
	for _, tc := range cases {
		err := (&Config{AppEnv: tc.env, AuthInternalSecret: tc.secret}).Validate()
		if (err != nil) != tc.wantErr {
			t.Errorf("env=%q secret=%q: err=%v wantErr=%v", tc.env, tc.secret, err, tc.wantErr)
		}
	}
}

func TestAllowedWebOriginsParsesCommaList(t *testing.T) {
	got := (&Config{WebOrigin: " https://a.example.com, https://b.example.com ,"}).AllowedWebOrigins()
	if len(got) != 2 || got[0] != "https://a.example.com" || got[1] != "https://b.example.com" {
		t.Fatalf("unexpected origins: %v", got)
	}
}

func TestValidateRejectsWildcardWebOrigin(t *testing.T) {
	if err := (&Config{AppEnv: "development", WebOrigin: "*"}).Validate(); err == nil {
		t.Fatal("wildcard WEB_ORIGIN must be rejected")
	}
	if err := (&Config{AppEnv: "development", WebOrigin: "https://app.example.com"}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizedIngestAliasAndValidation(t *testing.T) {
	cases := []struct {
		raw       string
		wantAlias string
		wantErr   bool
	}{
		{"", "", false},
		{"   ", "", false},
		{"e", "/e", false},
		{"/e/", "/e", false},
		{" /collect ", "/collect", false},
		{"/", "/", true},
		{"/e?foo=bar", "/e?foo=bar", true},
		{"/e bad", "/e bad", true},
	}
	for _, tc := range cases {
		cfg := &Config{AppEnv: "development", IngestAlias: tc.raw}
		if got := cfg.NormalizedIngestAlias(); got != tc.wantAlias {
			t.Errorf("raw=%q: NormalizedIngestAlias()=%q want %q", tc.raw, got, tc.wantAlias)
		}
		err := cfg.Validate()
		if (err != nil) != tc.wantErr {
			t.Errorf("raw=%q: Validate() err=%v wantErr=%v", tc.raw, err, tc.wantErr)
		}
	}
}
