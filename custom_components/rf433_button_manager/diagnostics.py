"""No station names, URLs, credentials, timestamps or raw readings."""

from .const import CONF_INTERVAL, CONF_PRUNE, DEFAULT_INTERVAL


async def async_get_config_entry_diagnostics(hass, entry):
    coordinator = entry.runtime_data
    data = coordinator.data or {}
    return {
        "last_poll_succeeded": coordinator.last_update_success,
        "poll_seconds": entry.options.get(CONF_INTERVAL, DEFAULT_INTERVAL),
        "remove_unshared": entry.options.get(CONF_PRUNE, True),
        "stations": len(data),
        "stale_stations": sum(v["stale"] for v in data.values()),
    }
