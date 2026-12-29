"""Shared settings for the RF433 Button Manager integration."""

DOMAIN = "rf433_button_manager"
DEFAULT_URL = "http://127.0.0.1:8787"
DEFAULT_INTERVAL = 30
CONF_INTERVAL = "poll_seconds"
CONF_PRUNE = "remove_unshared"
CONF_CA = "ca_certificate"
BINARY_KEYS = ("battery_ok", "online")
# The manager sends only the selected readings. Missing is distinct from zero.
LIMITS = {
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
