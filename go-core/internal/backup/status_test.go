package backup

import "testing"

func TestCheckS3ConfigRedactsSecretsAndReportsReadiness(t *testing.T) {
	status := CheckS3Config(
		"https://oss-cn-hangzhou.aliyuncs.com",
		"researchops-backups",
		"cn-hangzhou",
		"daily/",
		"access-key-id",
		"secret-access-key",
	)

	if !status.Ready {
		t.Fatalf("expected ready status: %#v", status)
	}
	if status.EndpointHost != "oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("unexpected endpoint host: %q", status.EndpointHost)
	}
	if !status.AccessKeyIDConfigured || !status.SecretAccessKeyConfigured {
		t.Fatalf("expected credential flags: %#v", status)
	}
}

func TestCheckS3ConfigRequiresCredentialPair(t *testing.T) {
	status := CheckS3Config("s3.example.test", "bucket", "", "", "access-key-id", "")
	if status.Ready {
		t.Fatalf("expected not ready without secret key: %#v", status)
	}
	if status.EndpointHost != "s3.example.test" {
		t.Fatalf("unexpected endpoint host: %q", status.EndpointHost)
	}
}
