"""Exercise the actual HA flow and registries in an isolated container."""

import asyncio
from datetime import datetime, timezone
import json
from pathlib import Path
import shutil
import sys
import tempfile

from aiohttp import web
from homeassistant import bootstrap, loader
from homeassistant.core import HomeAssistant
from homeassistant.helpers import entity_registry as er

ROOT = Path(__file__).resolve().parents[2]
DOMAIN = "rf433_button_manager"
COMPONENT = ROOT / "custom_components" / DOMAIN
KEY = "a" * 64
ADMIN = "b" * 64
SAMPLE = {
    "at": datetime.now(timezone.utc).isoformat(), "stale": False,
    "temperature_C": 15.5, "humidity": 75, "wind_avg_km_h": 0,
    "dew_point_C": 11.1, "wind_max_km_h": 9, "wind_dir_deg": 180,
    "rain_mm": 14.2, "battery_ok": True,
}


def structure():
    assert list((ROOT / "custom_components").glob("*/manifest.json")) == [COMPONENT / "manifest.json"]
    manifest = json.loads((COMPONENT / "manifest.json").read_text())
    assert manifest["domain"] == DOMAIN and manifest["config_flow"]
    assert json.loads((ROOT / "hacs.json").read_text())["name"] == manifest["name"]
    assert (COMPONENT / "strings.json").read_bytes() == (COMPONENT / "translations/en.json").read_bytes()
    assert (COMPONENT / "brand/icon.png").is_file()


async def test(root):
    key, feed = KEY, {"garden": SAMPLE}
    requests = []

    async def handler(request):
        requests.append((request.method, request.path))
        auth = request.headers.get("Authorization")
        if request.path == "/healthz":
            assert not auth
            return web.json_response({"status": "running", "version": "0.5.0"})
        assert request.path == "/api/weather"
        if auth == "Bearer " + ADMIN or (not request.query and auth == "Bearer " + key):
            return web.json_response(feed)
        return web.json_response({}, status=401)

    app = web.Application()
    app.router.add_get("/{path:.*}", handler)
    runner = web.AppRunner(app)
    await runner.setup()
    await web.TCPSite(runner, "127.0.0.1", 8787).start()
    hass = HomeAssistant(root)
    loader.async_setup(hass)
    hass.config.skip_pip = True
    hass.config.skip_pip_packages = set()
    try:
        config = {"homeassistant": {
            "name": "Test", "latitude": 0, "longitude": 0, "elevation": 0,
            "time_zone": "UTC", "unit_system": "metric", "currency": "EUR",
        }}
        assert await bootstrap.async_from_config_dict(config, hass) is not None
        await hass.async_start()
        await hass.async_block_till_done()
        flow = hass.config_entries.flow
        form = await flow.async_init(DOMAIN, context={"source": "user"})
        assert form["step_id"] == "local", form["type"]
        fid = form["flow_id"]
        for token, reason in [("bad", "invalid_auth"), ("f" * 64, "invalid_auth"), (ADMIN, "wrong_scope")]:
            result = await flow.async_configure(fid, {"token": token})
            assert result["errors"].get("token") == reason, result.get("errors")
        result = await flow.async_configure(fid, {"token": f'rf433_weather_auth: "Bearer {KEY}"'})
        assert result["type"] == "create_entry", result.get("errors")
        entry = result["result"]
        await hass.async_block_till_done()
        assert entry.state.value == "loaded", entry.state
        print("PASS local setup, scope check, copy-once token")
        registry = er.async_get(hass)

        def rows():
            return {e.unique_id.split(":", 1)[1]: e for e in
                    er.async_entries_for_config_entry(registry, entry.entry_id)}

        def state(field):
            return hass.states.get(rows()["garden:" + field].entity_id).state

        async def poll(count=1):
            for _ in range(count):
                await entry.runtime_data.async_refresh()
                await hass.async_block_till_done()

        assert len(rows()) == 10, list(rows())
        assert len({e.device_id for e in rows().values()}) == 1
        assert float(state("wind_avg_km_h")) == 0
        assert float(state("temperature_C")) == 15.5
        assert state("battery_ok") == "off" and state("online") == "on"
        battery = rows()["garden:battery_ok"]
        assert battery.original_name == "Battery status", battery.original_name
        battery_id = battery.entity_id
        original = rows()["garden:temperature_C"].entity_id
        feed["garden"] = {"stale": True}
        await poll(4)
        assert state("online") == "off" and state("temperature_C") == "unavailable"
        assert await hass.config_entries.async_reload(entry.entry_id)
        await hass.async_block_till_done()
        assert state("temperature_C") == "unavailable"
        feed["garden"] = dict(SAMPLE, battery_ok=False)
        feed["deck"] = dict(SAMPLE, pressure_hPa=1001, light_lux=0, moisture=30,
                            uvi=0, rssi_dbfs=-18, snr_db=10)
        await poll()
        assert state("battery_ok") == "on" and state("online") == "on"
        assert rows()["garden:battery_ok"].entity_id == battery_id
        assert rows()["garden:temperature_C"].entity_id == original
        assert len(rows()) == 26, list(rows())
        print("PASS stale data, restart, recovery and all measurement types")
        from custom_components.rf433_button_manager.const import LIMITS
        from custom_components.rf433_button_manager.sensor import DESCRIPTIONS
        assert set(DESCRIPTIONS) == set(LIMITS) | {"at"}
        feed["lab"] = {k: max(low, 0) for k, (low, high) in LIMITS.items()}
        feed["lab"].update(at=SAMPLE["at"], stale=False, water_leak=False,
                           contact_open=True, motion_detected=False, battery_ok=True)
        await poll()
        def lab_state(k):
            return hass.states.get(rows()["lab:" + k].entity_id).state
        assert all(lab_state(k) not in ("unknown", "unavailable") for k in LIMITS)
        assert [lab_state(k) for k in ("contact_open", "motion_detected", "water_leak")] == ["on", "off", "off"]
        feed["lab"].update(contact_open=False, water_leak=True, motion_detected=True)
        await poll()
        assert [lab_state(k) for k in ("contact_open", "motion_detected", "water_leak")] == ["off", "on", "on"]
        feed["lab"] = {"stale": True}
        await poll()
        assert lab_state("water_leak") == "unavailable"
        assert rows()["garden:battery_ok"].entity_id == battery_id
        assert rows()["garden:temperature_C"].entity_id == original
        del feed["lab"]
        await poll(3)
        print("PASS expanded numeric and binary sensors, stale states, stable IDs")
        del feed["deck"]
        await poll(2)
        assert len(rows()) == 26
        await poll()
        assert len(rows()) == 10, list(rows())
        options = hass.config_entries.options
        form = await options.async_init(entry.entry_id)
        saved = await options.async_configure(form["flow_id"], {"poll_seconds": 60, "remove_unshared": False})
        assert saved["type"] == "create_entry"
        await hass.async_block_till_done()
        assert entry.runtime_data.update_interval.total_seconds() == 60
        feed.clear()
        await poll(4)
        assert state("temperature_C") == "unavailable"
        feed["garden"] = SAMPLE
        form = await flow.async_init(DOMAIN, context={"source": "reconfigure", "entry_id": entry.entry_id})
        changed = await flow.async_configure(form["flow_id"], {"url": "http://localhost:8787"})
        assert changed.get("reason") == "reconfigure_successful", changed.get("errors")
        await hass.async_block_till_done()
        key = "c" * 64
        await poll()
        pending = [f for f in flow.async_progress_by_handler(DOMAIN) if f["context"]["source"] == "reauth"]
        assert len(pending) == 1
        fixed = await flow.async_configure(pending[0]["flow_id"], {"token": key})
        assert fixed.get("reason") == "reauth_successful", fixed.get("errors")
        await hass.async_block_till_done()
        assert state("online") == "on"
        assert await hass.config_entries.async_unload(entry.entry_id)
        assert set(requests) == {("GET", "/api/weather"), ("GET", "/healthz")}
        print("PASS automatic cleanup, options, reconfiguration, reauthentication, unload")
    finally:
        await hass.async_stop(force=True)
        await runner.cleanup()


if __name__ == "__main__":
    structure()
    with tempfile.TemporaryDirectory() as root:
        shutil.copytree(ROOT / "custom_components", Path(root) / "custom_components")
        sys.path.insert(0, root)
        asyncio.run(test(root))
