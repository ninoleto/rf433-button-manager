"""Read the opt-in feed only. Never follow redirects or log credentials."""

from __future__ import annotations

import asyncio
from datetime import datetime
import ipaddress
import json
import re
import ssl
from urllib.parse import urlsplit

import aiohttp

from .const import BINARY_KEYS, LIMITS


class FeedError(Exception):
    """Unexpected response or unavailable manager."""


class InvalidKey(FeedError):
    """The read-only key was rejected."""


class WrongScope(FeedError):
    """This key can read more than the sensor feed."""


class CertificateError(FeedError):
    """The server certificate could not be verified."""


def parse_key(value: str) -> str:
    """Accept the full copy-once line from dev.2, a bearer value or the key."""
    match = re.fullmatch(
        r"""(?:rf433_(?:weather|sensor)_auth:\s*)?["']?(?:Bearer\s+)?([0-9a-f]{64})["']?""",
        value.strip(),
    )
    if not match:
        raise InvalidKey
    return match[1]


def normalize_url(value: str) -> str:
    """Accept the dashboard origin. Plain HTTP is only for local loopback."""
    value = value.strip()
    if any(c.isspace() or ord(c) < 32 for c in value) or "\\" in value:
        raise ValueError
    parsed = urlsplit(value)
    host = parsed.hostname
    if (not host or parsed.scheme not in {"http", "https"} or parsed.port == 0
            or parsed.username is not None or parsed.password is not None
            or parsed.query or parsed.fragment or "%" in host
            or parsed.path.rstrip("/") not in {"", "/api/weather"}):
        raise ValueError
    if host == "localhost":
        host = "127.0.0.1"
    if parsed.scheme == "http" and not ipaddress.ip_address(host).is_loopback:
        raise ValueError
    if ":" in host:
        host = f"[{host}]"
    suffix = f":{parsed.port}" if parsed.port and parsed.port != (443 if parsed.scheme == "https" else 80) else ""
    return f"{parsed.scheme}://{host}{suffix}"


def certificate_context(pem: str) -> ssl.SSLContext:
    """Trust this manager's public CA only for this client, with host checks."""
    if len(pem) > 16384 or not re.fullmatch(
        r"-----BEGIN CERTIFICATE-----[a-zA-Z0-9+/=\s]+-----END CERTIFICATE-----", pem
    ):
        raise CertificateError
    try:
        ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        ctx.load_verify_locations(cadata=pem)
        return ctx
    except (ValueError, ssl.SSLError) as exc:
        raise CertificateError from exc


def parse_feed(raw: object) -> dict:
    if not isinstance(raw, dict) or len(raw) > 32:
        raise FeedError
    result = {}
    for alias, item in raw.items():
        if (not re.fullmatch("[a-z][a-z0-9_]{0,30}", alias)
                or not isinstance(item, dict) or type(item.get("stale")) is not bool):
            raise FeedError
        if item["stale"]:
            result[alias] = {"stale": True}
            continue
        try:
            when = datetime.fromisoformat(item["at"])
            if when.tzinfo is None:
                raise FeedError
        except (ValueError, TypeError, KeyError) as exc:
            raise FeedError from exc
        record = {"at": when, "stale": False}
        for field, (low, high) in LIMITS.items():
            val = item.get(field)
            if type(val) in (float, int) and low <= val <= high:
                record[field] = val
        for field in BINARY_KEYS:
            if type(item.get(field)) is bool:
                record[field] = item[field]
        result[alias] = record
    return result


class WeatherClient:
    """A local sensor feed with a restricted read-only credential."""

    def __init__(self, session, url, key, context=True):
        self.session = session
        self.url = url
        self._key = key
        self._context = context

    async def _get(self, path, *, authenticated=True, check_scope=False):
        headers = {"Authorization": f"Bearer {self._key}"} if authenticated else {}
        try:
            async with asyncio.timeout(8):
                async with self.session.get(
                    self.url + path, headers=headers,
                    allow_redirects=False, ssl=self._context,
                ) as response:
                    if check_scope:
                        # dev.2 limits the sensor key to GET with no query string.
                        if response.status == 200:
                            raise WrongScope
                        if response.status != 401:
                            raise FeedError
                        return None
                    if response.status in (401, 403):
                        raise InvalidKey
                    if response.status != 200 or response.content_type != "application/json":
                        raise FeedError
                    content = bytearray()
                    async for chunk in response.content.iter_chunked(8192):
                        content.extend(chunk)
                        if len(content) > 65536:
                            raise FeedError
                    return json.loads(content)
        except (aiohttp.ClientSSLError, ssl.SSLError) as exc:
            raise CertificateError from exc
        except (aiohttp.ClientError, TimeoutError, ValueError, RecursionError) as exc:
            raise FeedError from exc

    async def check_server(self):
        info = await self._get("/healthz", authenticated=False)
        if not isinstance(info, dict) or info.get("status") != "running" or not info.get("version"):
            raise FeedError

    async def validate(self):
        await self.check_server()
        data = await self.read()
        await self._get("/api/weather?scope=check", check_scope=True)
        return data

    async def read(self):
        return parse_feed(await self._get("/api/weather"))
