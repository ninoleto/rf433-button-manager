"""Synchronize the station inventory, preserving names across source changes."""

from homeassistant.core import callback
from homeassistant.helpers import device_registry as dr, entity_registry as er
from homeassistant.helpers.update_coordinator import CoordinatorEntity

from .const import CONF_PRUNE, DOMAIN


def discover(hass, entry, async_add_entities, factory, descriptions):
    """Discover fields on every successful poll, including after an empty start."""
    coordinator = entry.runtime_data
    registry = er.async_get(hass)
    attached = set()
    absent = {}
    prefix = f"{entry.entry_id}:"
    for row in er.async_entries_for_config_entry(registry, entry.entry_id):
        if row.platform != DOMAIN or not row.unique_id.startswith(prefix):
            continue
        alias, _, key = row.unique_id[len(prefix):].partition(":")
        if key in descriptions:
            attached.add((alias, key))

    def build(alias, key):
        return factory(entry, alias, descriptions[key])

    # Registered sensors start unavailable after a restart with stale data.
    if attached:
        async_add_entities([build(*pair) for pair in sorted(attached)])

    @callback
    def sync():
        if not coordinator.last_update_success:
            absent.clear()
            return
        data = coordinator.data
        wanted = {
            (alias, key)
            for alias, record in data.items()
            for key in descriptions
            if key == "online" or key in record
        }
        added = wanted - attached
        if added:
            attached.update(added)
            async_add_entities([build(*pair) for pair in sorted(added)])
        if not entry.options.get(CONF_PRUNE, True):
            return
        for pair in list(attached):
            alias, key = pair
            if pair in wanted or data.get(alias, {}).get("stale"):
                absent.pop(pair, None)
                continue
            absent[pair] = absent.get(pair, 0) + 1
            if absent[pair] < 3:
                continue
            uid = f"{prefix}{alias}:{key}"
            for row in er.async_entries_for_config_entry(registry, entry.entry_id):
                if row.platform == DOMAIN and row.unique_id == uid:
                    registry.async_remove(row.entity_id)
                    break
            attached.remove(pair)
            absent.pop(pair, None)
            if alias not in data:
                devices = dr.async_get(hass)
                device = devices.async_get_device(identifiers={(DOMAIN, prefix + alias)})
                if device and not any(
                    e.config_entry_id == entry.entry_id
                    for e in er.async_entries_for_device(registry, device.id, include_disabled_entities=True)
                ):
                    devices.async_update_device(device.id, remove_config_entry_id=entry.entry_id)

    entry.async_on_unload(coordinator.async_add_listener(sync))
    sync()


class WeatherEntity(CoordinatorEntity):
    """One local alias represents one Home Assistant device."""

    _attr_has_entity_name = True

    def __init__(self, entry, alias, description):
        super().__init__(entry.runtime_data)
        self.alias = alias
        self.entity_description = description
        station = f"{entry.entry_id}:{alias}"
        self._attr_unique_id = f"{station}:{description.key}"
        self._attr_device_info = dr.DeviceInfo(
            identifiers={(DOMAIN, station)},
            name="RF " + alias.replace("_", " ").title(),
            manufacturer="RF433 Button Manager",
            model="Shared weather station",
        )

    @property
    def record(self):
        return self.coordinator.data.get(self.alias, {})

    @property
    def available(self):
        if not super().available or not self.record:
            return False
        key = self.entity_description.key
        return key == "online" or (not self.record["stale"] and key in self.record)
