"""Explicit sensor states, reception and low-battery flags."""

from homeassistant.components.binary_sensor import (
    BinarySensorDeviceClass, BinarySensorEntity, BinarySensorEntityDescription,
)
from homeassistant.const import EntityCategory

from .entity import WeatherEntity, discover

PARALLEL_UPDATES = 0

DESCRIPTIONS = {
    "battery_ok": BinarySensorEntityDescription(
        key="battery_ok", translation_key="battery_low",
        device_class=BinarySensorDeviceClass.BATTERY,
        entity_category=EntityCategory.DIAGNOSTIC,
    ),
    "water_leak": BinarySensorEntityDescription(
        key="water_leak", translation_key="water_leak",
        device_class=BinarySensorDeviceClass.MOISTURE,
    ),
    "contact_open": BinarySensorEntityDescription(
        key="contact_open", translation_key="contact_open",
        device_class=BinarySensorDeviceClass.OPENING,
    ),
    "motion_detected": BinarySensorEntityDescription(
        key="motion_detected", translation_key="motion_detected",
        device_class=BinarySensorDeviceClass.MOTION,
    ),
    "online": BinarySensorEntityDescription(
        key="online", translation_key="online",
        device_class=BinarySensorDeviceClass.CONNECTIVITY,
        entity_category=EntityCategory.DIAGNOSTIC,
    ),
}


async def async_setup_entry(hass, entry, async_add_entities):
    discover(hass, entry, async_add_entities, WeatherStatus, DESCRIPTIONS)


class WeatherStatus(WeatherEntity, BinarySensorEntity):
    @property
    def is_on(self):
        if self.entity_description.key == "online":
            return not self.record.get("stale", True)
        if self.entity_description.key != "battery_ok":
            return self.record.get(self.entity_description.key)
        battery_ok = self.record.get("battery_ok")
        return None if battery_ok is None else not battery_ok
