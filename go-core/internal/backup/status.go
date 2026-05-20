package backup

import (
	"net/url"
	"strings"
)

type S3ConfigStatus struct {
	EndpointConfigured        bool   `json:"endpoint_configured"`
	EndpointHost              string `json:"endpoint_host"`
	BucketConfigured          bool   `json:"bucket_configured"`
	Bucket                    string `json:"bucket,omitempty"`
	RegionConfigured          bool   `json:"region_configured"`
	Region                    string `json:"region,omitempty"`
	PrefixConfigured          bool   `json:"prefix_configured"`
	Prefix                    string `json:"prefix,omitempty"`
	AccessKeyIDConfigured     bool   `json:"access_key_id_configured"`
	SecretAccessKeyConfigured bool   `json:"secret_access_key_configured"`
	Ready                     bool   `json:"ready"`
}

func CheckS3Config(endpoint, bucket, region, prefix, accessKeyID, secretAccessKey string) S3ConfigStatus {
	endpoint = strings.TrimSpace(endpoint)
	bucket = strings.TrimSpace(bucket)
	region = strings.TrimSpace(region)
	prefix = strings.TrimSpace(prefix)
	accessKeyID = strings.TrimSpace(accessKeyID)
	secretAccessKey = strings.TrimSpace(secretAccessKey)

	return S3ConfigStatus{
		EndpointConfigured:        endpoint != "",
		EndpointHost:              endpointHost(endpoint),
		BucketConfigured:          bucket != "",
		Bucket:                    bucket,
		RegionConfigured:          region != "",
		Region:                    region,
		PrefixConfigured:          prefix != "",
		Prefix:                    prefix,
		AccessKeyIDConfigured:     accessKeyID != "",
		SecretAccessKeyConfigured: secretAccessKey != "",
		Ready:                     endpoint != "" && bucket != "" && accessKeyID != "" && secretAccessKey != "",
	}
}

func endpointHost(endpoint string) string {
	if endpoint == "" {
		return ""
	}
	if parsed, err := url.Parse(endpoint); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	if !strings.Contains(endpoint, "://") {
		if parsed, err := url.Parse("https://" + endpoint); err == nil && parsed.Host != "" {
			return parsed.Host
		}
	}
	return endpoint
}
