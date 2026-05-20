from __future__ import annotations

import hashlib
import hmac
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
from dataclasses import dataclass, field
from datetime import datetime, timezone


@dataclass
class S3CheckResult:
    ok: bool
    mode: str
    status_code: int
    endpoint_host: str
    bucket: str
    prefix: str = ""
    object_key: str = ""
    matched_keys: list[str] = field(default_factory=list)
    error: str = ""


class S3BackupChecker:
    def check(
        self,
        *,
        endpoint: str,
        bucket: str,
        region: str,
        access_key_id: str,
        secret_access_key: str,
        prefix: str = "",
        object_key: str = "",
        timeout: float = 5,
    ) -> S3CheckResult:
        endpoint = endpoint.strip()
        bucket = bucket.strip()
        region = (region or "us-east-1").strip()
        prefix = prefix.strip()
        object_key = object_key.strip()
        access_key_id = access_key_id.strip()
        secret_access_key = secret_access_key.strip()
        endpoint_host = _endpoint_host(endpoint)

        if not endpoint or not bucket or not access_key_id or not secret_access_key:
            return S3CheckResult(
                ok=False,
                mode="config",
                status_code=0,
                endpoint_host=endpoint_host,
                bucket=bucket,
                prefix=prefix,
                object_key=object_key,
                error="S3 endpoint, bucket, access key id, and secret access key are required",
            )

        if object_key:
            return self._head_object(endpoint, bucket, region, access_key_id, secret_access_key, object_key, timeout)
        return self._list_prefix(endpoint, bucket, region, access_key_id, secret_access_key, prefix, timeout)

    def _head_object(
        self,
        endpoint: str,
        bucket: str,
        region: str,
        access_key_id: str,
        secret_access_key: str,
        object_key: str,
        timeout: float,
    ) -> S3CheckResult:
        path = "/" + _quote_path(bucket) + "/" + _quote_path(object_key)
        status_code, body, error = _request(
            method="HEAD",
            endpoint=endpoint,
            path=path,
            query={},
            region=region,
            access_key_id=access_key_id,
            secret_access_key=secret_access_key,
            timeout=timeout,
        )
        ok = 200 <= status_code < 300
        return S3CheckResult(
            ok=ok,
            mode="head-object",
            status_code=status_code,
            endpoint_host=_endpoint_host(endpoint),
            bucket=bucket,
            object_key=object_key,
            matched_keys=[object_key] if ok else [],
            error=error or ("" if ok else (body.decode("utf-8", errors="replace") if body else "S3 object not found")),
        )

    def _list_prefix(
        self,
        endpoint: str,
        bucket: str,
        region: str,
        access_key_id: str,
        secret_access_key: str,
        prefix: str,
        timeout: float,
    ) -> S3CheckResult:
        path = "/" + _quote_path(bucket)
        status_code, body, error = _request(
            method="GET",
            endpoint=endpoint,
            path=path,
            query={"list-type": "2", "prefix": prefix, "max-keys": "1"},
            region=region,
            access_key_id=access_key_id,
            secret_access_key=secret_access_key,
            timeout=timeout,
        )
        keys = _parse_keys(body) if 200 <= status_code < 300 else []
        ok = bool(keys)
        return S3CheckResult(
            ok=ok,
            mode="list-prefix",
            status_code=status_code,
            endpoint_host=_endpoint_host(endpoint),
            bucket=bucket,
            prefix=prefix,
            matched_keys=keys,
            error=error or ("" if ok else "no S3 backup object matched the prefix"),
        )


def _request(
    *,
    method: str,
    endpoint: str,
    path: str,
    query: dict[str, str],
    region: str,
    access_key_id: str,
    secret_access_key: str,
    timeout: float,
) -> tuple[int, bytes, str]:
    url = _build_url(endpoint, path, query)
    now = datetime.now(timezone.utc)
    headers = _signed_headers(method, endpoint, path, query, region, access_key_id, secret_access_key, now)
    request = urllib.request.Request(url, method=method, headers=headers)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return int(response.status), response.read(), ""
    except urllib.error.HTTPError as exc:
        return int(exc.code), exc.read(), ""
    except Exception as exc:
        return 0, b"", str(exc)


def _signed_headers(
    method: str,
    endpoint: str,
    path: str,
    query: dict[str, str],
    region: str,
    access_key_id: str,
    secret_access_key: str,
    now: datetime,
) -> dict[str, str]:
    parsed = urllib.parse.urlparse(_normalize_endpoint(endpoint))
    host = parsed.netloc
    amz_date = now.strftime("%Y%m%dT%H%M%SZ")
    date_stamp = now.strftime("%Y%m%d")
    payload_hash = "UNSIGNED-PAYLOAD"
    canonical_query = _canonical_query(query)
    canonical_headers = f"host:{host}\nx-amz-content-sha256:{payload_hash}\nx-amz-date:{amz_date}\n"
    signed_headers = "host;x-amz-content-sha256;x-amz-date"
    canonical_request = "\n".join(
        [method, path, canonical_query, canonical_headers, signed_headers, payload_hash]
    )
    credential_scope = f"{date_stamp}/{region}/s3/aws4_request"
    string_to_sign = "\n".join(
        [
            "AWS4-HMAC-SHA256",
            amz_date,
            credential_scope,
            hashlib.sha256(canonical_request.encode("utf-8")).hexdigest(),
        ]
    )
    signing_key = _signing_key(secret_access_key, date_stamp, region)
    signature = hmac.new(signing_key, string_to_sign.encode("utf-8"), hashlib.sha256).hexdigest()
    authorization = (
        "AWS4-HMAC-SHA256 "
        f"Credential={access_key_id}/{credential_scope}, "
        f"SignedHeaders={signed_headers}, "
        f"Signature={signature}"
    )
    return {
        "Authorization": authorization,
        "x-amz-content-sha256": payload_hash,
        "x-amz-date": amz_date,
    }


def _signing_key(secret_access_key: str, date_stamp: str, region: str) -> bytes:
    key_date = hmac.new(("AWS4" + secret_access_key).encode("utf-8"), date_stamp.encode("utf-8"), hashlib.sha256).digest()
    key_region = hmac.new(key_date, region.encode("utf-8"), hashlib.sha256).digest()
    key_service = hmac.new(key_region, b"s3", hashlib.sha256).digest()
    return hmac.new(key_service, b"aws4_request", hashlib.sha256).digest()


def _build_url(endpoint: str, path: str, query: dict[str, str]) -> str:
    base = _normalize_endpoint(endpoint).rstrip("/")
    query_string = _canonical_query(query)
    if query_string:
        return f"{base}{path}?{query_string}"
    return f"{base}{path}"


def _normalize_endpoint(endpoint: str) -> str:
    endpoint = endpoint.strip()
    if "://" not in endpoint:
        return "https://" + endpoint
    return endpoint


def _endpoint_host(endpoint: str) -> str:
    if not endpoint:
        return ""
    parsed = urllib.parse.urlparse(_normalize_endpoint(endpoint))
    return parsed.netloc or endpoint


def _canonical_query(query: dict[str, str]) -> str:
    pairs = []
    for key, value in sorted(query.items()):
        pairs.append(f"{urllib.parse.quote(key, safe='-_.~')}={urllib.parse.quote(value, safe='-_.~')}")
    return "&".join(pairs)


def _quote_path(value: str) -> str:
    return urllib.parse.quote(value.strip("/"), safe="/-_.~")


def _parse_keys(body: bytes) -> list[str]:
    if not body:
        return []
    try:
        root = ET.fromstring(body)
    except ET.ParseError:
        return []
    keys = []
    for elem in root.iter():
        if elem.tag.endswith("Key") and elem.text:
            keys.append(elem.text)
    return keys
