"""Shared settings for the RF433 Button Manager integration."""

DOMAIN = "rf433_button_manager"
DEFAULT_URL = "http://127.0.0.1:8787"
DEFAULT_INTERVAL = 30
CONF_INTERVAL = "poll_seconds"
CONF_PRUNE = "remove_unshared"
CONF_CA = "ca_certificate"
BINARY_KEYS = ("battery_ok", "water_leak", "contact_open", "motion_detected")
# The manager sends only the selected readings. Missing is distinct from zero.
LIMITS = {
    "temperature_1_C": (-80, 550),
    "temperature_2_C": (-80, 550),
    "temperature_3_C": (-80, 550),
    "temperature_4_C": (-80, 550),
    "temperature_5_C": (-80, 550),
    "temperature_6_C": (-80, 550),
    "depth_cm": (0, 100_000),
    "pressure_kPa": (0, 3_000),
    "power_W": (-10_000_000, 10_000_000),
    "power0_W": (-10_000_000, 10_000_000),
    "power1_W": (-10_000_000, 10_000_000),
    "power2_W": (-10_000_000, 10_000_000),
    "energy_kWh": (0, 1_000_000_000_000),
    "current_A": (-10_000, 10_000),
    "voltage_V": (0, 10_000),
    "co2_ppm": (0, 1_000_000),
    "pm1_ug_m3": (0, 100_000),
    "pm2_5_ug_m3": (0, 100_000),
    "pm10_ug_m3": (0, 100_000),
    "battery_pct": (0, 100),
    "temperature_C": (-80, 120),
    "humidity": (0, 100),
    "dew_point_C": (-150, 60),
    "wind_avg_km_h": (0, 500),
    "wind_max_km_h": (0, 500),
    "wind_dir_deg": (0, 360),
    "rain_mm": (0, 1_000_000),
    "pressure_hPa": (100, 1200),
    "light_lux": (0, 500_000),
    "uvi": (0, 50),
    "moisture": (0, 100),
    "rssi_dbfs": (-300, 100),
    "snr_db": (-300, 300),
}
