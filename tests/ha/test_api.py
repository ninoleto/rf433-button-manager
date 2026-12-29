"""Run with python3 tests/ha/test_api.py in an environment with aiohttp."""

from datetime import datetime, timezone
from pathlib import Path
import sys
import types
import unittest

from aiohttp import ClientSession, web

# Load the independent protocol layer without booting Home Assistant.
package = types.ModuleType("test_component")
package.__path__ = [str(Path(__file__).resolve().parents[2] / "custom_components/rf433_button_manager")]
sys.modules[package.__name__] = package
from test_component.api import (
    CertificateError, FeedError, InvalidKey, WeatherClient, WrongScope,
    certificate_context, normalize_url, parse_feed, parse_key,
)


class TestInputs(unittest.TestCase):
    def test_address(self):
        for invalid in ("http://example.org", "http://192.0.2.2:8787",
                        "https://x@example.org", "https://example.org/a",
                        "https://host:42?query", "https://[::1]:bad"):
            with self.assertRaises(ValueError):
                normalize_url(invalid)
        self.assertEqual(normalize_url("http://localhost:8787/"), "http://127.0.0.1:8787")
        self.assertEqual(normalize_url("https://HOST/api/weather"), "https://host")
        self.assertEqual(normalize_url("http://[::1]:8787"), "http://[::1]:8787")
        with self.assertRaises(CertificateError):
            certificate_context("-----BEGIN PRIVATE KEY-----")

    def test_credentials(self):
        key = "a" * 64
        for line in (key, f"Bearer {key}", f'rf433_weather_auth: "Bearer {key}"'):
            self.assertEqual(parse_key(line), key)
        for invalid in ("", key[:-1], key + "0", "wrong: " + key, key + "\nX: y"):
            with self.assertRaises(InvalidKey):
                parse_key(invalid)

    def test_feed(self):
        for invalid in ([], {"a": {}}, {"a": {"stale": False}}, {"bad key": {"stale": True}},
                        {"a": {"stale": 1}}, {"a": {"stale": False, "at": "2026-01-01"}}):
            with self.assertRaises(FeedError):
                parse_feed(invalid)
        now = datetime.now(timezone.utc)
        record = {"stale": False, "at": now.isoformat(), "temperature_C": 0, "humidity": 102,
                  "rain_mm": False, "wind_dir_deg": 361, "unknown": 2, "battery_ok": False}
        self.assertEqual(parse_feed({"a": record})["a"],
                         {"stale": False, "at": now, "temperature_C": 0, "battery_ok": False})
        self.assertEqual(parse_feed({"a": dict(record, stale=True)}), {"a": {"stale": True}})
        self.assertEqual(parse_feed({}), {})


class TestHTTP(unittest.IsolatedAsyncioTestCase):
    async def test_protocol(self):
        seen = []
        mode = "normal"

        async def handler(request):
            seen.append(request.path)
            self.assertEqual(request.method, "GET")
            if request.path == "/healthz":
                self.assertNotIn("Authorization", request.headers)
                return web.json_response({"status": "running", "version": "test"})
            self.assertEqual(request.path, "/api/weather")
            self.assertEqual(request.headers["Authorization"], "Bearer " + "a" * 64)
            if mode == "redirect":
                return web.Response(status=302, headers={"Location": "/other"})
            if mode == "oversize":
                return web.json_response({"a": "x" * 65536})
            if mode == "bad":
                return web.Response(body=b"broken", content_type="application/json")
            if mode == "revoked" or (request.query and mode != "admin"):
                return web.json_response({}, status=401)
            return web.json_response({"a": {"stale": True}})

        app = web.Application()
        app.router.add_get("/{path:.*}", handler)
        runner = web.AppRunner(app)
        await runner.setup()
        self.addAsyncCleanup(runner.cleanup)
        await web.TCPSite(runner, "127.0.0.1", 0).start()
        async with ClientSession() as session:
            client = WeatherClient(session, f"http://127.0.0.1:{runner.addresses[0][1]}", "a" * 64)
            self.assertEqual(await client.validate(), {"a": {"stale": True}})
            for mode, error in (("admin", WrongScope), ("revoked", InvalidKey),
                                ("redirect", FeedError), ("oversize", FeedError), ("bad", FeedError)):
                with self.assertRaises(error):
                    await client.validate()
            self.assertNotIn("/other", seen)


if __name__ == "__main__":
    unittest.main()
