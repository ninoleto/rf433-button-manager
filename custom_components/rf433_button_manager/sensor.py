"""Sensor measurements in their native units."""

from homeassistant.components.sensor import (
    SensorDeviceClass as DeviceClass,
    SensorEntity,
    SensorEntityDescription,
    SensorStateClass as StateClass,
)
from homeassistant.const import EntityCategory

from .entity import WeatherEntity, discover

PARALLEL_UPDATES = 0


def metric(key, unit, device_class=None, state=StateClass.MEASUREMENT, diagnostic=False):
    return SensorEntityDescription(
        key=key, translation_key=key.lower(),
        native_unit_of_measurement=unit, device_class=device_class, state_class=state,
        entity_category=EntityCategory.DIAGNOSTIC if diagnostic else None,
    )


DESCRIPTIONS = {desc.key: desc for desc in (
    metric("temperature_C", "°C", DeviceClass.TEMPERATURE),
    metric("humidity", "%", DeviceClass.HUMIDITY),
    metric("dew_point_C", "°C", DeviceClass.TEMPERATURE),
    metric("wind_avg_km_h", "km/h", DeviceClass.WIND_SPEED),
    metric("wind_max_km_h", "km/h", DeviceClass.WIND_SPEED),
    metric("wind_dir_deg", "°", DeviceClass.WIND_DIRECTION, StateClass.MEASUREMENT_ANGLE),
    metric("rain_mm", "mm", DeviceClass.PRECIPITATION, StateClass.TOTAL_INCREASING),
    metric("pressure_hPa", "hPa", DeviceClass.ATMOSPHERIC_PRESSURE),
    metric("light_lux", "lx", DeviceClass.ILLUMINANCE),
    metric("uvi", None),
    metric("moisture", "%", DeviceClass.MOISTURE),
    metric("rssi_dbfs", "dBFS", diagnostic=True),
    metric("snr_db", "dB", diagnostic=True),
    metric("temperature_1_C", "°C", DeviceClass.TEMPERATURE),
    metric("temperature_2_C", "°C", DeviceClass.TEMPERATURE),
    metric("temperature_3_C", "°C", DeviceClass.TEMPERATURE),
    metric("temperature_4_C", "°C", DeviceClass.TEMPERATURE),
    metric("temperature_5_C", "°C", DeviceClass.TEMPERATURE),
    metric("temperature_6_C", "°C", DeviceClass.TEMPERATURE),
    metric("depth_cm", "cm", DeviceClass.DISTANCE),
    metric("pressure_kPa", "kPa", DeviceClass.PRESSURE),
    metric("power_W", "W", DeviceClass.POWER),
    metric("power0_W", "W", DeviceClass.POWER),
    metric("power1_W", "W", DeviceClass.POWER),
    metric("power2_W", "W", DeviceClass.POWER),
    metric("energy_kWh", "kWh", DeviceClass.ENERGY, StateClass.TOTAL_INCREASING),
    metric("current_A", "A", DeviceClass.CURRENT),
    metric("voltage_V", "V", DeviceClass.VOLTAGE),
    metric("co2_ppm", "ppm", DeviceClass.CO2),
    metric("pm1_ug_m3", "µg/m³", DeviceClass.PM1),
    metric("pm2_5_ug_m3", "µg/m³", DeviceClass.PM25),
    metric("pm10_ug_m3", "µg/m³", DeviceClass.PM10),
    metric("battery_pct", "%", DeviceClass.BATTERY, diagnostic=True),
    metric("at", None, DeviceClass.TIMESTAMP, state=None, diagnostic=True),
)}


async def async_setup_entry(hass, entry, async_add_entities):
    discover(hass, entry, async_add_entities, WeatherSensor, DESCRIPTIONS)


class WeatherSensor(WeatherEntity, SensorEntity):
    @property
    def native_value(self):
        return self.record.get(self.entity_description.key)
